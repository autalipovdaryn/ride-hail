package ws

import (
	"encoding/json"
	"log/slog"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

const (
	writeWait       = 10 * time.Second
	pongWait        = 60 * time.Second
	pingWait        = 30 * time.Second
	readLimit int64 = 5120
)

// type driverMatcher interface {
// 	HandleDriverResponse(passengerID string, msg []byte) error
// }

type Client struct {
	passengerID string

	conn *websocket.Conn
	send chan []byte
	done chan struct{}

	closeOnce sync.Once

	log *slog.Logger
}

func NewClient(passengerID string, conn *websocket.Conn, log *slog.Logger) *Client {
	return &Client{
		passengerID: passengerID,
		conn:        conn,
		send:        make(chan []byte, 256),
		done:        make(chan struct{}),
		log:         log,
	}
}

func (c *Client) Send(msg []byte) {
	select {
	case <-c.done:
		return
	case c.send <- msg:
	default:
		c.log.Error("send channel is full", slog.String("passenger_id", c.passengerID))
	}
}

type errMessage struct {
	Type    string `json:"type"`
	Message string `json:"message"`
}

func (c *Client) sendErr(t string, msg string) {
	m, err := json.Marshal(errMessage{
		Type:    t,
		Message: msg,
	})
	if err != nil {
		// логируем, но не останавливаем
		c.log.Error("error to marshal error message to passenger", slog.Any("error", err))
		return
	}
	c.Send(m)
}

func (c *Client) ReadPump() {
	defer func() {

		c.Close()

		c.log.Info("client disconnected", slog.String("passenger_id", c.passengerID))
	}()

	c.conn.SetReadDeadline(time.Now().Add(pongWait))
	c.conn.SetReadLimit(readLimit)

	c.conn.SetPongHandler(func(appData string) error {
		c.conn.SetReadDeadline(time.Now().Add(pongWait))
		return nil
	})

	for {

		_, _, err := c.conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseAbnormalClosure, websocket.CloseGoingAway) {
				c.log.Error("passenger connect error", slog.String("passenger_id", c.passengerID), slog.Any("error", err))
			}
			return

		}

		// // TODO: add service: handle driver responses
		// if err = c.matchService.HandleDriverResponse(c.passengerID, msg); err != nil {
		// 	switch {
		// 	case errors.Is(err, errs.ErrInvalidMessageFormat):
		// 		// var errMessage = errMessage{
		// 		// 	Type:    "ride_response",
		// 		// 	Message: err.Error(),
		// 		// }

		// 		// m, err := json.Marshal(errMessage)
		// 		// if err != nil {
		// 		// 	c.log.Error("error to marshal error message to driver", slog.Any("error", err))
		// 		// 	return
		// 		// }

		// 		// c.Send(m)
		// 		c.sendErr("ride_response", err.Error())

		// 		time.Sleep(1 * time.Second)
		// 		return
		// 	case errors.Is(err, errs.ErrCanNotAcceptRide):
		// 		c.sendErr("ride_response", err.Error())

		// 		time.Sleep(1 * time.Second)
		// 		return
		// 	case errors.Is(err, errs.ErrNotFound):
		// 		// var errMessage = errMessage{
		// 		// 	Type:    "ride_response",
		// 		// 	Message: "you need to log-in",
		// 		// }

		// 		// m, err := json.Marshal(errMessage)
		// 		// if err != nil {
		// 		// 	c.log.Error("error to marshal error message to driver", slog.Any("error", err))
		// 		// 	return
		// 		// }

		// 		// c.Send(m)
		// 		c.sendErr("ride_response", "you need to log-in")

		// 		time.Sleep(1 * time.Second)
		// 		return
		// 	default:
		// 		// c.log.Error("handle driver response error", slog.Any("error", err))
		// 		// var errMessage = errMessage{
		// 		// 	Type:    "ride_response",
		// 		// 	Message: "internal server error",
		// 		// }

		// 		// m, err := json.Marshal(errMessage)
		// 		// if err != nil {
		// 		// 	c.log.Error("error to marshal error message to driver", slog.Any("error", err))
		// 		// 	return
		// 		// }

		// 		// c.Send(m)

		// 		c.sendErr("ride_response", "internal server error")

		// 		time.Sleep(1 * time.Second)
		// 		return
		// 	}

		// }

	}
}

func (c *Client) WritePump() {
	ticker := time.NewTicker(pingWait)

	defer func() {
		c.conn.WriteControl(
			websocket.CloseMessage,
			websocket.FormatCloseMessage(websocket.CloseNormalClosure, ""),
			time.Now().Add(writeWait),
		)
		ticker.Stop()
		c.conn.Close()
	}()

	for {
		select {
		case <-c.done:
			return
		case <-ticker.C:
			if err := c.conn.WriteControl(
				websocket.PingMessage,
				nil,
				time.Now().Add(writeWait),
			); err != nil {
				return
			}
		case msg, ok := <-c.send:
			if !ok {
				return
			}

			c.conn.SetWriteDeadline(time.Now().Add(writeWait))

			if err := c.conn.WriteMessage(websocket.TextMessage, msg); err != nil {
				c.log.Error("write msg to client error", slog.String("driver_id", c.passengerID), slog.Any("error", err))
				return
			}

		}
	}
}

func (c *Client) Close() {
	c.closeOnce.Do(func() {
		close(c.done)
		c.conn.Close()
	})
}
