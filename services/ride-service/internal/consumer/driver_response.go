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

const (
	ExchangeNameDriverTopic = "driver_topic"
)

const (
	QueueNameDriverResponses = "driver_responses"
)

const (
	DriverResponseRoutingKey = "driver.response.*"
)

type service interface {
	HandleDriverResponse(ctx context.Context, msg models.DriverResponse) error
}

type DriverResponseConsumer struct {
	prefetch int
	log      *slog.Logger

	srv service

	ch *amqp.Channel
	mu sync.Mutex

	driverResponseQueue amqp.Queue
}

func NewDriverResponse(conn *amqp.Connection, log *slog.Logger, prefetch int, srv service) (*DriverResponseConsumer, error) {
	const op = "DriverResponseConsumer.NewDriverResponse"

	if prefetch <= 0 {
		prefetch = 10
	}

	ch, err := conn.Channel()
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	c := &DriverResponseConsumer{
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

func (c *DriverResponseConsumer) declareTopology(ch *amqp.Channel) error {
	const op = "DriverResponseConsumer.declareTopology"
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
		QueueNameDriverResponses,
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
		QueueNameDriverResponses,
		DriverResponseRoutingKey,
		ExchangeNameDriverTopic,
		false,
		nil,
	); err != nil {
		ch.Close()
		return fmt.Errorf("%s: %w", op, err)
	}

	c.mu.Lock()
	c.driverResponseQueue = queue
	c.mu.Unlock()

	return nil
}

func (c *DriverResponseConsumer) ListenAndServe(ctx context.Context) error {
	driverResponseQueueMsgs, err := c.ch.ConsumeWithContext(
		ctx,
		c.driverResponseQueue.Name,
		"driver-response",
		false,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		return err
	}

	c.log.Info("Driver response consumer started listening")
	wg := &sync.WaitGroup{}

	for {
		select {
		case <-ctx.Done():
			c.log.Info("received context message about shutdown in driver response consumer")
			wg.Wait()
			c.safeCloseChannel()
			return nil
		case msg, ok := <-driverResponseQueueMsgs:
			if !ok {
				c.log.Info("driver response queue is close")
				wg.Wait()
				c.safeCloseChannel()
				return errors.New("driver response queue is close")
			}
			wg.Add(1)

			go func(m amqp.Delivery) {
				defer wg.Done()
				if err := c.HandleDriverResponse(ctx, m); err != nil {
					c.log.Error("handle message error",
						slog.Any("error", err),
						slog.String("action", "message_processing_failed"),
						slog.String("queue", QueueNameDriverResponses),
					)
					_ = m.Nack(false, true)
					return
				}

				_ = m.Ack(false)

			}(msg)

		}
	}

}

func (c *DriverResponseConsumer) HandleDriverResponse(ctx context.Context, msg amqp.Delivery) error {
	var driverRespMsg models.DriverResponse

	if err := json.Unmarshal(msg.Body, &driverRespMsg); err != nil {
		c.log.Error("invalid message, unmarshal error", slog.Any("error", err))
		return fmt.Errorf("unmarshal error: %w", err)
	}

	if err := c.srv.HandleDriverResponse(ctx, driverRespMsg); err != nil {
		if errors.Is(err, errs.ErrNoDrivers) {
			c.log.Info("not found ride in handle driver response",
				slog.String("ride_id", driverRespMsg.RideID),
				slog.String("correlation_id", driverRespMsg.CorrelationID))
			return nil
		}

		return err
	}

	// TODO: call service(): handleDriverResponse

	// if err := c.srv.MatchDriver(
	// 	ctx,
	// 	driverMatchReq,
	// ); err != nil {

	// 	if errors.Is(err, errs.ErrClientNotConnected) {
	// 		c.log.Info("client not connected",
	// 			slog.String("ride_id", driverMatchReq.RideID),
	// 			slog.String("vehicle_type", driverMatchReq.RideType),
	// 			slog.String("correlation_id", driverMatchReq.CorrelationId))
	// 		return nil
	// 	}
	// 	return err
	// }

	return nil
}

func (c *DriverResponseConsumer) safeCloseChannel() {
	defer func() {
		if rec := recover(); rec != nil {
			c.log.Warn("recovered from panic while closing channel", slog.Any("panic", rec))
		}
	}()

	if c.ch != nil {
		_ = c.ch.Close()
	}
}
