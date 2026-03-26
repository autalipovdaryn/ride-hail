package consumer

import (
	"context"
	errs "driver-service/internal/errors"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"sync"

	amqp "github.com/rabbitmq/amqp091-go"
)

const (
	ExchangeNameRideTopic = "ride_topic"
)

const (
	QueueNameDriverMatching = "driver_matching"
)

const (
	DriverMatchingRoutingKey = "ride.request.*"
)

type DriverMatchConsumer struct {
	prefetch int
	log      *slog.Logger

	srv service

	ch *amqp.Channel
	mu sync.Mutex

	driverMatchingQueue amqp.Queue
}

type service interface {
	MatchDriver(ctx context.Context, lat float64, lon float64, vehicleType string, rideId string, correlationId string) error
}

func NewDriverMatch(conn *amqp.Connection, log *slog.Logger, prefetch int, srv service) (*DriverMatchConsumer, error) {
	const op = "DriverMatchConsumer.NewDriverMatch"

	ch, err := conn.Channel()
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	c := &DriverMatchConsumer{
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

func (c *DriverMatchConsumer) declareTopology(ch *amqp.Channel) error {
	const op = "DriverMatchConsumer.declareTopology"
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
		QueueNameDriverMatching,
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
		QueueNameDriverMatching,
		DriverMatchingRoutingKey,
		ExchangeNameRideTopic,
		false,
		nil,
	); err != nil {
		ch.Close()
		return fmt.Errorf("%s: %w", op, err)
	}

	c.mu.Lock()
	c.driverMatchingQueue = queue
	c.mu.Unlock()

	return nil
}

func (c *DriverMatchConsumer) ListenAndServe(ctx context.Context) error {
	driverMatchingQueueMsgs, err := c.ch.ConsumeWithContext(
		ctx,
		c.driverMatchingQueue.Name,
		"driver-match",
		false,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		return err
	}

	c.log.Info("Driver match consumer started listening")
	wg := &sync.WaitGroup{}

	for {
		select {
		case <-ctx.Done():
			c.log.Info("received context message about shutdown in driver matching consumer")
			wg.Wait()
			c.safeCloseChannel()
			return nil
		case msg, ok := <-driverMatchingQueueMsgs:
			if !ok {
				c.log.Info("driverMatchingQueue is close")
				wg.Wait()
				c.safeCloseChannel()
				return nil
			}
			wg.Add(1)

			go func(m amqp.Delivery) {
				defer wg.Done()
				if err := c.HandleDriverMatching(ctx, m); err != nil {
					c.log.Error("handle message error",
						slog.Any("error", err),
						slog.String("action", "message_processing_failed"),
						slog.String("queue", QueueNameDriverMatching),
					)
					_ = m.Nack(false, true)
					return
				}

				_ = m.Ack(false)

			}(msg)

		}
	}

}

type msgDriverMatch struct {
	RideID           string   `json:"ride_id"`
	RideNumber       string   `json:"ride_number"`
	PickupLocation   location `json:"pickup_location"`
	DistanceLocation location `json:"destination_location"`
	RideType         string   `json:"ride_type"`
	EstimatedFare    float64  `json:"estimated_fare"`
	DistanceKM       float64  `json:"max_distance_km"`
	TimeoutSeconds   int8     `json:"timeout_seconds"`
	CorrelationId    string   `json:"correlation_id"`
}

type location struct {
	Lat     float64 `json:"lat"`
	Lon     float64 `json:"lng"`
	Address string  `json:"address"`
}

func (c *DriverMatchConsumer) HandleDriverMatching(ctx context.Context, msg amqp.Delivery) error {
	var driverMatchReq msgDriverMatch
	if err := json.Unmarshal(msg.Body, &driverMatchReq); err != nil {
		return fmt.Errorf("unmarshal error: %w", err)
	}

	if err := c.srv.MatchDriver(ctx, driverMatchReq.PickupLocation.Lat, driverMatchReq.PickupLocation.Lon, driverMatchReq.RideType, driverMatchReq.RideID, driverMatchReq.CorrelationId); err != nil {
		if errors.Is(err, errs.ErrNoDrivers) {
			c.log.Info("no available drivers found",
				slog.String("ride_id", driverMatchReq.RideID),
				slog.String("vehicle_type", driverMatchReq.RideType),
				slog.String("correlation_id", driverMatchReq.CorrelationId))
			return nil
		}
		return err
	}

	return nil
}

func (c *DriverMatchConsumer) safeCloseChannel() {
	defer func() {
		if rec := recover(); rec != nil {
			c.log.Warn("recovered from panic while closing channel", slog.Any("panic", rec))
		}
	}()

	if c.ch != nil {
		_ = c.ch.Close()
	}
}
