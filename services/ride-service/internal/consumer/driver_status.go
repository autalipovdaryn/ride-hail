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

// const (
//
//	ExchangeNameDriverTopic = "driver_topic"
//
// )
// driver_status	driver_topic	driver.status.*	Driver status updates
const (
	QueueNameDriverStatus = "driver_status"
)

const (
	DriverStatusRoutingKey = "driver.status.*"
)

type driverStatusService interface {
	HandleDriverStatus(ctx context.Context, msg models.DriverStatus) error
}

type DriverStatusConsumer struct {
	prefetch int
	log      *slog.Logger

	srv driverStatusService

	ch *amqp.Channel
	mu sync.Mutex

	driverStatusQueue amqp.Queue
}

func NewDriverStatus(conn *amqp.Connection, log *slog.Logger, prefetch int, srv driverStatusService) (*DriverStatusConsumer, error) {
	const op = "DriverStatusConsumer.NewDriverStatus"

	if prefetch <= 0 {
		prefetch = 10
	}

	ch, err := conn.Channel()
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	c := &DriverStatusConsumer{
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

func (c *DriverStatusConsumer) declareTopology(ch *amqp.Channel) error {
	const op = "DriverStatusConsumer.declareTopology"
	if err := ch.Qos(
		c.prefetch,
		0,
		false,
	); err != nil {
		ch.Close()
		return fmt.Errorf("%s: %w", op, err)
	}
	err := ch.ExchangeDeclare(
		ExchangeNameDriverTopic,
		"topic",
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
		QueueNameDriverStatus,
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
		QueueNameDriverStatus,
		DriverStatusRoutingKey,
		ExchangeNameDriverTopic,
		false,
		nil,
	); err != nil {
		ch.Close()
		return fmt.Errorf("%s: %w", op, err)
	}

	c.mu.Lock()
	c.driverStatusQueue = queue
	c.mu.Unlock()

	return nil
}

func (c *DriverStatusConsumer) ListenAndServe(ctx context.Context) error {
	driverStatusQueueMsgs, err := c.ch.ConsumeWithContext(
		ctx,
		c.driverStatusQueue.Name,
		"driver-status",
		false,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		return err
	}

	c.log.Info("Driver Status consumer started listening")
	wg := &sync.WaitGroup{}

	for {
		select {
		case <-ctx.Done():
			c.log.Info("received context message about shutdown in driver Status consumer")
			wg.Wait()
			c.safeCloseChannel()
			return nil
		case msg, ok := <-driverStatusQueueMsgs:
			if !ok {
				c.log.Info("driver Status queue is close")
				wg.Wait()
				c.safeCloseChannel()
				return errors.New("driver Status queue is close")
			}
			wg.Add(1)

			go func(m amqp.Delivery) {
				defer wg.Done()
				if err := c.HandleDriverStatus(ctx, m); err != nil {
					c.log.Error("handle message error",
						slog.Any("error", err),
						slog.String("action", "message_processing_failed"),
						slog.String("queue", QueueNameDriverStatus),
					)
					_ = m.Nack(false, true)
					return
				}

				_ = m.Ack(false)

			}(msg)

		}
	}

}

func (c *DriverStatusConsumer) HandleDriverStatus(ctx context.Context, msg amqp.Delivery) error {
	var driverStatusMsg models.DriverStatus

	if err := json.Unmarshal(msg.Body, &driverStatusMsg); err != nil {
		c.log.Error("invalid message, unmarshal error", slog.Any("error", err))
		return fmt.Errorf("unmarshal error: %w", err)
	}

	if err := c.srv.HandleDriverStatus(ctx, driverStatusMsg); err != nil {
		if errors.Is(err, errs.ErrNotFound) {
			c.log.Info(
				"not found ride in handle driver status",
				slog.String("ride_id", driverStatusMsg.RideID),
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

func (c *DriverStatusConsumer) safeCloseChannel() {
	defer func() {
		if rec := recover(); rec != nil {
			c.log.Warn("recovered from panic while closing channel", slog.Any("panic", rec))
		}
	}()

	if c.ch != nil {
		_ = c.ch.Close()
	}
}
