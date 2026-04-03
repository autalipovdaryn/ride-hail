package handler

import (
	errs "driver-service/internal/errors"
	"driver-service/internal/models"
	"driver-service/internal/ws"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/gorilla/websocket"
)

type driverMatchService interface {
	HandleDriverResponse(driverID string, msg []byte) error
}

// type driverSessionService interface {
// 	CheckDriverStatus(ctx context.Context, driverID string, status string) (bool, error)
// }

// type locationHistory interface {
// 	UpdateDriverLocationApi(ctx context.Context, driverId string, lat, lon, acc, speed, headingDegrees float64) (string, error)
// 	UpdateDriverLocationWS(ctx context.Context, driverId string, lat, lon, acc, speed, headingDegrees float64) (string, error)
// }

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin:     func(r *http.Request) bool { return true },
}

const (
	authTimeout = 5 * time.Second
	pongWait    = 60 * time.Second
)

type errMessage struct {
	Type    string `json:"type"`
	Message string `json:"message"`
}

type authMessage struct {
	Type  string `json:"type"`
	Token string `json:"token"`
}

// type UserService interface {
// 	RegisterUser(ctx context.Context, email, role, password string, input struct {
// 		Email         string `json:"email"`
// 		Role          string `json:"role"`
// 		Password      string `json:"password"`
// 		LicenseNumber string `json:"license"`
// 		Rate          string `json:"vehicle_type"`
// 		VehicleMake   string `json:"vehicle_make"`
// 		VehicleModel  string `json:"vehicle_model"`
// 		VehicleColor  string `json:"vehicle_color"`
// 		VehiclePlate  string `json:"vehicle_plate"`
// 		VehicleYear   int    `json:"vehicle_year"`
// 	}) (string, string, error)
// 	LoginUser(ctx context.Context, email, password string) (string, string, error)
// 	CheckToken(tokenStr string) (string, models.UserRole, error)
// }

func (h *Handler) ServeWS(w http.ResponseWriter, r *http.Request) {

	// ws://{host}/ws/drivers/{driver_id}

	driverID := r.PathValue("driver_id")
	if driverID == "" {
		http.Error(w, "driver id is empty", http.StatusBadRequest)
		return
	}

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}

	client := ws.NewClient(driverID, conn, h.log, h.driverMatchSRV, h.locationHistoryService)
	registered := false
	defer func() {
		if registered {
			h.hub.Unregister(client)
		}
		client.Close()
	}()

	go client.WritePump()

	conn.SetReadDeadline(time.Now().Add(authTimeout))
	_, msg, err := conn.ReadMessage()
	if err != nil {
		var errMessage = errMessage{
			Type:    "auth",
			Message: "authentication timeout or failed to read message",
		}

		m, err := json.Marshal(errMessage)
		if err != nil {
			h.log.Error("error to marshal error message to client", slog.Any("error", err))
			return
		}

		client.Send(m)

		time.Sleep(1 * time.Second)
		return
	}

	var authMsg authMessage

	if err = json.Unmarshal(msg, &authMsg); err != nil {
		var errMessage = errMessage{
			Type:    "auth",
			Message: "invalid message format",
		}

		m, err := json.Marshal(errMessage)
		if err != nil {
			h.log.Error("error to marshal error message to client", slog.Any("error", err))
			return
		}

		client.Send(m)

		time.Sleep(1 * time.Second)
		return
	}

	if authMsg.Type != "auth" {
		var errMessage = errMessage{
			Type:    "auth",
			Message: "invalid message format",
		}

		m, err := json.Marshal(errMessage)
		if err != nil {
			h.log.Error("error to marshal error message to client", slog.Any("error", err))
			return
		}

		client.Send(m)

		time.Sleep(1 * time.Second)
		return
	}

	str := strings.TrimPrefix(authMsg.Token, "Bearer ")
	tokenStr := strings.TrimSpace(str)

	driverIdFromToken, role, err := h.userService.CheckToken(tokenStr)
	if err != nil {
		var errMessage = errMessage{
			Type:    "auth",
			Message: "invalid token",
		}

		m, err := json.Marshal(errMessage)
		if err != nil {
			h.log.Error("error to marshal error message to client", slog.Any("error", err))
			return
		}

		client.Send(m)

		time.Sleep(1 * time.Second)
		return
	}

	if role != models.UserRoleDRIVER {
		var errMessage = errMessage{
			Type:    "auth",
			Message: "invalid ROLE",
		}

		m, err := json.Marshal(errMessage)
		if err != nil {
			h.log.Error("error to marshal error message to client", slog.Any("error", err))
			return
		}

		client.Send(m)

		time.Sleep(1 * time.Second)
		return
	}

	if driverIdFromToken != driverID {
		var errMessage = errMessage{
			Type:    "auth",
			Message: "invalid ID",
		}

		m, err := json.Marshal(errMessage)
		if err != nil {
			h.log.Error("error to marshal error message to client", slog.Any("error", err))
			return
		}

		client.Send(m)

		time.Sleep(1 * time.Second)
		return
	}

	// TODO: check driver status

	status, err := h.sessionService.CheckDriverStatus(r.Context(), driverID)
	if err != nil {
		if errors.Is(err, errs.ErrNotFound) {
			var errMessage = errMessage{
				Type:    "auth",
				Message: "you need to log-in",
			}

			m, err := json.Marshal(errMessage)
			if err != nil {
				h.log.Error("error to marshal error message to client", slog.Any("error", err))
				return
			}

			client.Send(m)

			time.Sleep(1 * time.Second)
			return
		}
		var errMessage = errMessage{
			Type:    "auth",
			Message: "internal server error",
		}

		m, err := json.Marshal(errMessage)
		if err != nil {
			h.log.Error("error to marshal error message to client", slog.Any("error", err))
			return
		}

		client.Send(m)

		time.Sleep(1 * time.Second)
		return
	}

	if status == string(models.DriverStatusOFFLINE) {
		var errMessage = errMessage{
			Type:    "auth",
			Message: "you need to be online",
		}

		m, err := json.Marshal(errMessage)
		if err != nil {
			h.log.Error("error to marshal error message to client", slog.Any("error", err))
			return
		}

		client.Send(m)

		time.Sleep(1 * time.Second)
		return
	}

	conn.SetReadDeadline(time.Now().UTC().Add(pongWait))
	h.hub.Register(client)
	registered = true

	var successMessage = errMessage{
		Type:    "auth_success",
		Message: "authenticated successfully",
	}

	m, err := json.Marshal(successMessage)
	if err != nil {
		h.log.Error("error to marshal error message to client", slog.Any("error", err))
		return
	}
	client.Send(m)

	h.log.Info("driver authenticated via WebSocket", slog.String("driver_id", driverID))

	client.ReadPump()
}
