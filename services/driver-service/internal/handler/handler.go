package handler

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
)

type Handler struct {
	Addr           string
	userService    UserService
	sessionService driverSessionService
	log            *slog.Logger
}

func New(addr string, userService UserService, sessionService driverSessionService, log *slog.Logger) *Handler {
	return &Handler{
		Addr:           addr,
		userService:    userService,
		sessionService: sessionService,
		log:            log,
	}
}

func (h *Handler) Router() *http.ServeMux {
	mux := http.NewServeMux()

	// auth
	mux.Handle("/drivers/users/rigister", h.Recovery(h.LogRequest(http.HandlerFunc(h.Register))))
	mux.Handle("/drivers/users/login", h.Recovery(h.LogRequest(http.HandlerFunc(h.Login))))

	// sessions
	mux.Handle("/drivers/{driver_id}/online", h.Recovery(h.LogRequest(h.CheckToken(http.HandlerFunc(h.DriverOnline)))))
	mux.Handle("/drivers/{driver_id}/offline", h.Recovery(h.LogRequest(h.CheckToken(http.HandlerFunc(h.DriverOffline)))))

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
