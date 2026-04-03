package consumer

import (
	"context"
	errs "driver-service/internal/errors"
	"driver-service/internal/models"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"sync"

	amqp "github.com/rabbitmq/amqp091-go"
)

// const (
// 	ExchangeNameRideTopic = "ride_topic"
// )

const (
	QueueNameRideStatus = "ride_status"
)

const (
	RideStatusRoutingKey = "ride.status.*"
)

type rideStatusService interface {
	HandleRideStatus(ctx context.Context, msg models.RideStatus) error
}

type RideStatusConsumer struct {
	prefetch int
	log      *slog.Logger

	srv rideStatusService

	ch *amqp.Channel
	mu sync.Mutex

	rideStatusQueue amqp.Queue
}

func NewRideStatus(conn *amqp.Connection, log *slog.Logger, prefetch int, srv rideStatusService) (*RideStatusConsumer, error) {
	const op = "RideStatusConsumer.NewRideStatus"

	if prefetch <= 0 {
		prefetch = 10
	}

	ch, err := conn.Channel()
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	c := &RideStatusConsumer{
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

func (c *RideStatusConsumer) declareTopology(ch *amqp.Channel) error {
	const op = "RideStatusConsumer.declareTopology"
	if err := ch.Qos(
		c.prefetch,
		0,
		false,
	); err != nil {
		ch.Close()
		return fmt.Errorf("%s: %w", op, err)
	}
	err := ch.ExchangeDeclare(
		ExchangeNameRideTopic,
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
		QueueNameRideStatus,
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
		QueueNameRideStatus,
		RideStatusRoutingKey,
		ExchangeNameRideTopic,
		false,
		nil,
	); err != nil {
		ch.Close()
		return fmt.Errorf("%s: %w", op, err)
	}

	c.mu.Lock()
	c.rideStatusQueue = queue
	c.mu.Unlock()

	return nil
}

func (c *RideStatusConsumer) ListenAndServe(ctx context.Context) error {
	rideStatusMsgs, err := c.ch.ConsumeWithContext(
		ctx,
		c.rideStatusQueue.Name,
		"ride-status",
		false,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		return err
	}

	c.log.Info("Ride status consumer started listening")
	wg := &sync.WaitGroup{}

	for {
		select {
		case <-ctx.Done():
			c.log.Info("received context message about shutdown in ride status consumer")
			wg.Wait()
			c.safeCloseChannel()
			return nil
		case msg, ok := <-rideStatusMsgs:
			if !ok {
				c.log.Info("ride status queue is close")
				wg.Wait()
				c.safeCloseChannel()
				return errors.New("ride status queue is close")
			}
			wg.Add(1)

			go func(m amqp.Delivery) {
				defer wg.Done()
				if err := c.HandleRideStatus(ctx, m); err != nil {
					c.log.Error("handle message error",
						slog.Any("error", err),
						slog.String("action", "message_processing_failed"),
						slog.String("queue", QueueNameRideStatus),
					)
					_ = m.Nack(false, true)
					return
				}

				_ = m.Ack(false)

			}(msg)

		}
	}

}

func (c *RideStatusConsumer) HandleRideStatus(ctx context.Context, msg amqp.Delivery) error {
	var rideStatus models.RideStatus
	if err := json.Unmarshal(msg.Body, &rideStatus); err != nil {
		c.log.Error("invalid message, unmarshal error", slog.Any("error", err))
		return fmt.Errorf("unmarshal error: %w", err)
	}

	if err := c.srv.HandleRideStatus(ctx, rideStatus); err != nil {
		if errors.Is(err, errs.ErrNotFound) {
			c.log.Info("no available drivers or invalid coordinate",
				slog.String("ride_id", rideStatus.RideID),
				slog.String("driver_id", rideStatus.DriverID))
			return nil
		}
		return err
	}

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

func (c *RideStatusConsumer) safeCloseChannel() {
	defer func() {
		if rec := recover(); rec != nil {
			c.log.Warn("recovered from panic while closing channel", slog.Any("panic", rec))
		}
	}()

	if c.ch != nil {
		_ = c.ch.Close()
	}
}
