package driverresponse

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"ride-service/internal/models"
	"ride-service/internal/ws"
)

type rideRepository interface {
	MatchRide(ctx context.Context, tx *sql.Tx, rideID, driverID string) (passengerID string, rideNumber string, err error)
}

type rideEventRepository interface {
	SetRideEvent(ctx context.Context, tx *sql.Tx, rideEvent models.RideEvent) error
}

type outboxRepository interface {
	InsertOutboxEvent(ctx context.Context, tx *sql.Tx, event models.OutboxEvent) error
}

type service struct {
	db  *sql.DB
	log *slog.Logger

	rideRepo      rideRepository
	rideEventRepo rideEventRepository
	outboxRepo    outboxRepository

	wsHub *ws.Hub
}

func NewService(db *sql.DB, rideRepo rideRepository, rideEventRepo rideEventRepository, outboxRepo outboxRepository, wsHub *ws.Hub, log *slog.Logger) *service {
	return &service{
		db:  db,
		log: log,

		rideRepo:      rideRepo,
		rideEventRepo: rideEventRepo,
		outboxRepo:    outboxRepo,

		wsHub: wsHub,
	}
}

func (s *service) HandleDriverResponse(ctx context.Context, msg models.DriverResponse) error {
	body, err := json.Marshal(map[string]string{
		"old_status": string(models.RideStatusREQUESTED),
		"new_status": string(models.RideStatusMATCHED),
		"driver_id":  msg.DriverID,
	})
	if err != nil {
		s.log.Error("can not marshal event data", slog.Any("error", err))
		return err
	}

	event := models.RideEvent{
		RideID:    msg.RideID,
		Type:      models.EventTypeDRIVER_MATCHED,
		EventData: body,
	}

	msgToRideTopic := models.MsgRideTopicStatusUpdate{
		RideID:        msg.RideID,
		Status:        string(models.RideStatusMATCHED),
		Timestamp:     time.Now(),
		DriverID:      msg.DriverID,
		CorrelationID: msg.CorrelationID,
	}

	payload, err := json.Marshal(msgToRideTopic)
	if err != nil {
		s.log.Error("can not marshal message to ride topic about status matched", slog.Any("error", err))
		return err
	}

	routingKey := fmt.Sprintf("ride.status.%s", models.RideStatusMATCHED)

	outboxMsg := models.OutboxEvent{
		EventType:  models.EventTypeDRIVER_MATCHED,
		RoutingKey: routingKey,
		Payload:    payload,
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// TODO: Update ride status = 'MATCHED'
	// notFound, internal
	passengerID, rideNumber, err := s.rideRepo.MatchRide(ctx, tx, msg.RideID, msg.DriverID)
	if err != nil {
		return err
	}

	// TODO: Add ride event
	// internal
	if err = s.rideEventRepo.SetRideEvent(ctx, tx, event); err != nil {
		return err
	}

	// TODO: Publish status update to driver
	// internal
	if err = s.outboxRepo.InsertOutboxEvent(ctx, tx, outboxMsg); err != nil {
		return err
	}

	if err = tx.Commit(); err != nil {
		return err
	}

	notificationMsg := models.MatchNotification{
		Type:       "ride_status_update",
		RideID:     msg.RideID,
		DriverID:   msg.DriverID,
		RideNumber: rideNumber,
		Status:     string(models.RideStatusMATCHED),
		DriverInfo: models.DriverInformation{
			Rating:       msg.DriverInfo.Rating,
			VehicleAttrs: msg.DriverInfo.VehicleAttrs,
		},
		CorrelationID: msg.CorrelationID,
	}

	m, err := json.Marshal(notificationMsg)
	if err != nil {
		return err
	}

	// TODO: Send message notification to passenger
	if err = s.wsHub.SendToPassenger(passengerID, m); err != nil {
		s.log.Error("not send notification about matched", slog.String("passenger_id", passengerID), slog.Any("error", err))
	}

	return nil
}
