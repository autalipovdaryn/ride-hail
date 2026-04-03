package ws

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"sync"
	"time"

	errs "driver-service/internal/errors"
	"driver-service/internal/models"

	"github.com/gorilla/websocket"
)

const (
	writeWait       = 10 * time.Second
	pongWait        = 60 * time.Second
	pingWait        = 30 * time.Second
	readLimit int64 = 5120
)

const (
	TypeRideResponse   = "ride_response"
	TypeLocationUpdate = "location_update"
)

type BaseMessage struct {
	Type string `json:"type"`
}

type driverMatcher interface {
	HandleDriverResponse(driverID string, msg []byte) error
}

type locationService interface {
	UpdateDriverLocationWS(ctx context.Context, driverId, rideId string, lat, lon, acc, speed, headingDegrees float64) (string, error)
}

type Client struct {
	driverID string

	matchService driverMatcher
	locationSrv  locationService

	conn *websocket.Conn
	send chan []byte
	done chan struct{}

	closeOnce sync.Once

	log *slog.Logger
}

func NewClient(driverID string, conn *websocket.Conn, log *slog.Logger, matchService driverMatcher, locationSrv locationService) *Client {
	return &Client{
		driverID:     driverID,
		conn:         conn,
		send:         make(chan []byte, 256),
		done:         make(chan struct{}),
		matchService: matchService,
		locationSrv:  locationSrv,
		log:          log,
	}
}

func (c *Client) Send(msg []byte) {
	select {
	case <-c.done:
		return
	case c.send <- msg:
	default:
		c.log.Error("send channel is full", slog.String("driver_id", c.driverID))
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
		c.log.Error("error to marshal error message to driver", slog.Any("error", err))
		return
	}
	c.Send(m)
}

func (c *Client) ReadPump() {
	defer func() {
		c.Close()

		c.log.Info("client disconnected", slog.String("driver_id", c.driverID))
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
				c.log.Error("driver connect error", slog.String("driver_id", c.driverID), slog.Any("error", err))
			}
			return

		}

		var base BaseMessage

		if err := json.Unmarshal(msg, &base); err != nil {
			c.sendErr("invalid_message", "invalid message format")
			continue
		}

		switch base.Type {
		case TypeRideResponse:
			if err = c.matchService.HandleDriverResponse(c.driverID, msg); err != nil {
				c.log.Error("driver response handle error", slog.Any("error", err))
				switch {
				case errors.Is(err, errs.ErrInvalidMessageFormat):
					c.sendErr("ride_response", err.Error())

					time.Sleep(1 * time.Second)
					return
				case errors.Is(err, errs.ErrCanNotAcceptRide):
					c.sendErr("ride_response", err.Error())

					time.Sleep(1 * time.Second)
					return
				case errors.Is(err, errs.ErrNotFound):

					c.sendErr("ride_response", "you need to log-in")

					time.Sleep(1 * time.Second)
					return
				default:

					c.sendErr("ride_response", "internal server error")

					time.Sleep(1 * time.Second)
					return
				}

			}
		case TypeLocationUpdate:
			var m models.MsgFromDriverLocationUpdate
			if err = json.Unmarshal(msg, &m); err != nil {
				c.sendErr("location_update", errs.ErrInvalidMessageFormat.Error())

				time.Sleep(1 * time.Second)
				return
			}
			_, err := c.locationSrv.UpdateDriverLocationWS(
				context.Background(),
				c.driverID,
				m.RideID,
				m.Lat,
				m.Lon,
				m.AccuracyMeters,
				m.SpeedKMH,
				m.HeadingDegrees,
			)
			if err != nil {
				c.log.Error("driver location update handle error", slog.String("driver_id", c.driverID), slog.Any("error", err))
				c.sendErr("location_update", "internal server error")

				time.Sleep(1 * time.Second)
				return
			}
		default:
			c.sendErr("error", errs.ErrInvalidMessageFormat.Error())

			time.Sleep(1 * time.Second)
			return

		}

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
				c.log.Error("write msg to client error", slog.String("driver_id", c.driverID), slog.Any("error", err))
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
