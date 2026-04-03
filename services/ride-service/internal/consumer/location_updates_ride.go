package consumer

// queue name		binding exchange routing key
// driver_responses	driver_topic	driver.response.*

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	errs "ride-service/internal/errors"
	"ride-service/internal/models"
	"sync"

	amqp "github.com/rabbitmq/amqp091-go"
)

//location_updates_ride	location_fanout	N/A (fanout)	Location updates for ride service

const (
	ExchangeNameLocationFanout = "location_fanout"
)

const (
	QueueNameLocationUpdate = "location_updates_ride"
)

type locationUpdateService interface {
	HandleLocationUpdate(ctx context.Context, msg models.LocationUpdate) error
}

type LocationUpdateConsumer struct {
	prefetch int
	log      *slog.Logger

	srv locationUpdateService

	ch *amqp.Channel
	mu sync.Mutex

	locationUpdateQueue amqp.Queue
}

func NewLocationUpdate(conn *amqp.Connection, log *slog.Logger, prefetch int, srv locationUpdateService) (*LocationUpdateConsumer, error) {
	const op = "LocationUpdateConsumer.NewLocationUpdate"

	if prefetch <= 0 {
		prefetch = 10
	}

	ch, err := conn.Channel()
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	c := &LocationUpdateConsumer{
		ch:       ch,
		log:      log,
		prefetch: prefetch,
		srv:      srv,
	}

	if err = c.declareTopology(ch); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return c, nil
}

func (c *LocationUpdateConsumer) declareTopology(ch *amqp.Channel) error {
	const op = "LocationUpdateConsumer.declareTopology"
	if err := ch.Qos(
		c.prefetch,
		0,
		false,
	); err != nil {
		ch.Close()
		return fmt.Errorf("%s: %w", op, err)
	}
	err := ch.ExchangeDeclare(
		ExchangeNameLocationFanout,
		"fanout",
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		ch.Close()
		return fmt.Errorf("%s: %w", op, err)
	}

	queue, err := ch.QueueDeclare(
		QueueNameLocationUpdate,
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		ch.Close()
		return fmt.Errorf("%s: %w", op, err)
	}

	if err = ch.QueueBind(
		QueueNameLocationUpdate,
		"",
		ExchangeNameLocationFanout,
		false,
		nil,
	); err != nil {
		ch.Close()
		return fmt.Errorf("%s: %w", op, err)
	}

	c.mu.Lock()
	c.locationUpdateQueue = queue
	c.mu.Unlock()

	return nil
}

func (c *LocationUpdateConsumer) ListenAndServe(ctx context.Context) error {
	locationUpdateQueueMsgs, err := c.ch.ConsumeWithContext(
		ctx,
		c.locationUpdateQueue.Name,
		"location-update",
		false,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		return err
	}

	c.log.Info("Location Update consumer started listening")
	wg := &sync.WaitGroup{}

	for {
		select {
		case <-ctx.Done():
			c.log.Info("received context message about shutdown in Location Update consumer")
			wg.Wait()
			c.safeCloseChannel()
			return nil
		case msg, ok := <-locationUpdateQueueMsgs:
			if !ok {
				c.log.Info("Location Update queue is close")
				wg.Wait()
				c.safeCloseChannel()
				return errors.New("Location Update queue is close")
			}
			wg.Add(1)

			go func(m amqp.Delivery) {
				defer wg.Done()
				if err := c.HandleLocationUpdate(ctx, m); err != nil {
					c.log.Error("handle message error",
						slog.Any("error", err),
						slog.String("action", "message_processing_failed"),
						slog.String("queue", QueueNameLocationUpdate),
					)
					_ = m.Nack(false, true)
					return
				}

				_ = m.Ack(false)

			}(msg)

		}
	}

}

func (c *LocationUpdateConsumer) HandleLocationUpdate(ctx context.Context, msg amqp.Delivery) error {
	var locationUpdateMsg models.LocationUpdate

	if err := json.Unmarshal(msg.Body, &locationUpdateMsg); err != nil {
		c.log.Error("invalid message, unmarshal error", slog.Any("error", err))
		return fmt.Errorf("unmarshal error: %w", err)
	}

	if err := c.srv.HandleLocationUpdate(ctx, locationUpdateMsg); err != nil {
		if errors.Is(err, errs.ErrNotFound) {
			c.log.Info(
				"not found ride in handle Location Update",
				slog.String("ride_id", locationUpdateMsg.RideID),
			)
			return nil
		}
	}

	// if err := c.srv.HandleDriverStatus(ctx, driverStatusMsg); err != nil {
	// 	if errors.Is(err, errs.ErrNoDrivers) {
	// 		c.log.Info(
	// 			"not found ride in handle driver Status",
	// 			slog.String("ride_id", driverStatusMsg.RideID),
	// 		)
	// 		return nil
	// 	}

	// 	return err
	// }

	return nil
}

func (c *LocationUpdateConsumer) safeCloseChannel() {
	defer func() {
		if rec := recover(); rec != nil {
			c.log.Warn("recovered from panic while closing channel", slog.Any("panic", rec))
		}
	}()

	if c.ch != nil {
		_ = c.ch.Close()
	}
}
