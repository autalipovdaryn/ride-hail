package handler

import (
	"driver-service/internal/ws"
	"encoding/json"
	"log/slog"
	"net/http"
	"time"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin:     func(r *http.Request) bool { return true },
}

type errMessage struct {
	Type    string `json:"type"`
	Message string `json:"message"`
}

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

	client := ws.NewClient(driverID, conn, h.log)
	registered := false
	defer func() {
		if registered {
			h.hub.Unregister(client)
		}
		client.Close()
	}()

	conn.SetReadDeadline(time.Now().Add(5 * time.Second))
	msgType, msg, err := conn.ReadMessage()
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

	}
}
