package handler

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"net/http"

	"driver-service/internal/ws"
)

type Handler struct {
	Addr                   string
	userService            UserService
	sessionService         driverSessionService
	locationHistoryService locationHistory
	rideSrv                rideService
	log                    *slog.Logger
	hub                    *ws.Hub
	driverMatchSRV         driverMatchService
}

func New(addr string, userService UserService, sessionService driverSessionService, locationHistoryService locationHistory, hub *ws.Hub, log *slog.Logger, driverMatchSRV driverMatchService, rideSrv rideService) *Handler {
	return &Handler{
		Addr:                   addr,
		userService:            userService,
		sessionService:         sessionService,
		locationHistoryService: locationHistoryService,
		log:                    log,
		hub:                    hub,
		driverMatchSRV:         driverMatchSRV,
		rideSrv:                rideSrv,
	}
}

func (h *Handler) Router() *http.ServeMux {
	mux := http.NewServeMux()

	// auth
	mux.Handle("/drivers/users/rigister", h.Recovery(h.LogRequest(http.HandlerFunc(h.Register))))
	mux.Handle("/drivers/users/login", h.Recovery(h.LogRequest(http.HandlerFunc(h.Login))))

	// websocket
	mux.Handle("/ws/drivers/{driver_id}", http.HandlerFunc(h.ServeWS))

	// sessions
	mux.Handle("/drivers/{driver_id}/online", h.Recovery(h.LogRequest(h.CheckToken(http.HandlerFunc(h.DriverOnline)))))
	mux.Handle("/drivers/{driver_id}/offline", h.Recovery(h.LogRequest(h.CheckToken(http.HandlerFunc(h.DriverOffline)))))

	// update location
	mux.Handle("/drivers/{driver_id}/location", h.Recovery(h.LogRequest(h.CheckToken(http.HandlerFunc(h.UpdateLocation)))))

	// ride
	mux.Handle("/drivers/{driver_id}/arrived", h.Recovery(h.LogRequest(h.CheckToken(http.HandlerFunc(h.Arrived)))))
	mux.Handle("/drivers/{driver_id}/start", h.Recovery(h.LogRequest(h.CheckToken(http.HandlerFunc(h.StartRide)))))
	mux.Handle("/drivers/{driver_id}/complete", h.Recovery(h.LogRequest(h.CheckToken(http.HandlerFunc(h.CompleteRide)))))

	return mux
}

func getContextStringValueWithDefault(ctx context.Context, key string) string {
	if v := ctx.Value(key); v != nil {
		if value, ok := v.(string); ok {
			return value
		}
	}
	return ""
}

func ValidateCoordinates(lat, lng float64) error {
	if lat < -90 || lat > 90 {
		return fmt.Errorf("latitude must be between -90 and 90")
	}

	if lng < -180 || lng > 180 {
		return fmt.Errorf("longitude must be between -180 and 180")
	}

	// опционально — защита от мусора
	if lat == 0 && lng == 0 {
		return fmt.Errorf("coordinates cannot be (0,0)")
	}

	return nil
}

func ValidateLocationExtras(acc, speed, heading float64) error {
	// --- базовая защита (обязательно) ---
	if math.IsNaN(acc) || math.IsInf(acc, 0) ||
		math.IsNaN(speed) || math.IsInf(speed, 0) ||
		math.IsNaN(heading) || math.IsInf(heading, 0) {
		return errors.New("invalid numeric values")
	}

	// --- жёсткая валидация (DB-level логика) ---
	if acc < 0 {
		return errors.New("accuracy_meters must be >= 0")
	}

	if speed < 0 {
		return errors.New("speed_kmh must be >= 0")
	}

	if heading < 0 || heading > 360 {
		return errors.New("heading_degrees must be between 0 and 360")
	}

	// --- sanity checks (реальный мир) ---
	// accuracy: >1км — мусор
	if acc > 1000 {
		return errors.New("accuracy_meters too large")
	}

	// speed: >300 км/ч — почти точно ошибка GPS
	if speed > 300 {
		return errors.New("speed_kmh unrealistically high")
	}

	return nil
}
