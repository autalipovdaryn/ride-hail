package ws

import (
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
		_, msg, err := c.conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseAbnormalClosure, websocket.CloseGoingAway) {
				c.log.Error("passenger connect error", slog.String("passenger_id", c.passengerID), slog.Any("error", err))
			}
			return
		}

		c.Send(msg)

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
				c.log.Error("write msg to client error", slog.String("passenger_id", c.passengerID), slog.Any("error", err))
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
