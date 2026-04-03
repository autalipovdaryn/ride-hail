package driverstatus

import (
	"context"
	"database/sql"
	"encoding/json"
	"log/slog"

	errs "ride-service/internal/errors"
	"ride-service/internal/models"
	"ride-service/internal/ws"
)

type rideRepository interface {
	EnRouteRide(ctx context.Context, tx *sql.Tx, rideID string) (passengerID string, rideNumber string, err error)
	ArrivedRide(ctx context.Context, tx *sql.Tx, rideID string) (passengerID string, rideNumber string, err error)
	StartRide(ctx context.Context, tx *sql.Tx, rideID string) (passengerID string, rideNumber string, err error)
	CompleteRide(ctx context.Context, tx *sql.Tx, rideID string) (passengerID string, rideNumber string, err error)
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

func NewService(db *sql.DB, rideRepo rideRepository, rideEventRepo rideEventRepository, wsHub *ws.Hub, log *slog.Logger) *service {
	return &service{
		db:  db,
		log: log,

		rideRepo:      rideRepo,
		rideEventRepo: rideEventRepo,
		// outboxRepo:    outboxRepo,

		wsHub: wsHub,
	}
}

func (s *service) HandleDriverStatus(ctx context.Context, msg models.DriverStatus) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var notificationMsg models.StatusUpdateNotification
	var event models.RideEvent
	var passengerID string
	// var rideNumber string

	switch msg.Status {
	case models.DriverStatusEN_ROUTE:
		body, err := json.Marshal(map[string]string{
			"old_status": string(models.RideStatusMATCHED),
			"new_status": string(models.RideStatusEN_ROUTE),
			"driver_id":  msg.DriverID,
		})
		if err != nil {
			s.log.Error("can not marshal event data", slog.Any("error", err))
			return err
		}

		event = models.RideEvent{
			RideID:    msg.RideID,
			Type:      models.EventTypeSTATUS_CHANGED,
			EventData: body,
		}

		notificationMsg = models.StatusUpdateNotification{
			Type:    "ride_status_update",
			RideID:  msg.RideID,
			Status:  string(models.RideStatusEN_ROUTE),
			Message: "Your driver en route to pickup location",
		}

		passengerID, _, err = s.rideRepo.EnRouteRide(ctx, tx, msg.RideID)
		if err != nil {
			return err
		}

	case models.DriverStatusARRIVED:
		body, err := json.Marshal(map[string]string{
			"old_status": string(models.RideStatusEN_ROUTE),
			"new_status": string(models.RideStatusARRIVED),
			"driver_id":  msg.DriverID,
		})
		if err != nil {
			s.log.Error("can not marshal event data", slog.Any("error", err))
			return err
		}

		event = models.RideEvent{
			RideID:    msg.RideID,
			Type:      models.EventTypeDRIVER_ARRIVED,
			EventData: body,
		}

		notificationMsg = models.StatusUpdateNotification{
			Type:    "ride_status_update",
			RideID:  msg.RideID,
			Status:  string(models.RideStatusARRIVED),
			Message: "Your driver has arrived at the pickup location",
		}

		passengerID, _, err = s.rideRepo.ArrivedRide(ctx, tx, msg.RideID)
		if err != nil {
			return err
		}

	case models.DriverStatusBUSY:
		body, err := json.Marshal(map[string]string{
			"old_status": string(models.RideStatusARRIVED),
			"new_status": string(models.RideStatusIN_PROGRESS),
			"driver_id":  msg.DriverID,
		})
		if err != nil {
			s.log.Error("can not marshal event data", slog.Any("error", err))
			return err
		}

		event = models.RideEvent{
			RideID:    msg.RideID,
			Type:      models.EventTypeRIDE_STARTED,
			EventData: body,
		}

		notificationMsg = models.StatusUpdateNotification{
			Type:    "ride_status_update",
			RideID:  msg.RideID,
			Status:  string(models.RideStatusIN_PROGRESS),
			Message: "Your ride has started",
		}

		passengerID, _, err = s.rideRepo.StartRide(ctx, tx, msg.RideID)
		if err != nil {
			return err
		}

	case models.DriverStatusAVAILABLE:
		body, err := json.Marshal(map[string]string{
			"old_status": string(models.RideStatusIN_PROGRESS),
			"new_status": string(models.RideStatusCOMPLETED),
			"driver_id":  msg.DriverID,
		})
		if err != nil {
			s.log.Error("can not marshal event data", slog.Any("error", err))
			return err
		}

		event = models.RideEvent{
			RideID:    msg.RideID,
			Type:      models.EventTypeRIDE_COMPLETED,
			EventData: body,
		}

		notificationMsg = models.StatusUpdateNotification{
			Type:    "ride_status_update",
			RideID:  msg.RideID,
			Status:  string(models.RideStatusCOMPLETED),
			Message: "Your ride has completed",
		}

		passengerID, _, err = s.rideRepo.CompleteRide(ctx, tx, msg.RideID)
		if err != nil {
			return err
		}

	default:
		s.log.Error("invalid driver status", slog.String("driver_status", string(msg.Status)), slog.String("driver_id", msg.DriverID), slog.String("ride_id", msg.RideID))
		return errs.ErrInvalidDriverStatus
	}

	// TODO: Add ride event
	// internal
	if err = s.rideEventRepo.SetRideEvent(ctx, tx, event); err != nil {
		return err
	}

	if err = tx.Commit(); err != nil {
		return err
	}

	m, err := json.Marshal(notificationMsg)
	if err != nil {
		return err
	}

	// TODO: Send message notification to passenger
	if err = s.wsHub.SendToPassenger(passengerID, m); err != nil {
		s.log.Error("client not connected", slog.String("passenger_id", passengerID), slog.Any("error", err))
	}

	return nil
}
