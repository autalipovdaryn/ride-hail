package ridestatus

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"driver-service/internal/models"
	"driver-service/internal/ws"
)

type driverRepository interface {
	UpdateDriverStatus(ctx context.Context, tx *sql.Tx, driverId string, status string) (string, error)
}

// type rideRepository interface{}

type coordinatesRepository interface {
	GetPickupLocationByRideID(
		ctx context.Context,
		tx *sql.Tx,
		rideID string,
	) (models.Location, error)
}

type outboxRepository interface {
	InsertOutboxEvent(ctx context.Context, tx *sql.Tx, event models.OutboxEvent) error
}

type service struct {
	db  *sql.DB
	log *slog.Logger

	// rideRepo        rideRepository
	driverRepo      driverRepository
	coordinatesRepo coordinatesRepository
	// rideEventRepo rideEventRepository
	outboxRepo outboxRepository

	wsHub *ws.Hub
}

func NewService(db *sql.DB, driverRepo driverRepository, coordinatesRepo coordinatesRepository, outboxRepo outboxRepository, wsHub *ws.Hub, log *slog.Logger) *service {
	return &service{
		db:  db,
		log: log,

		driverRepo:      driverRepo,
		coordinatesRepo: coordinatesRepo,
		// rideRepo:        rideRepo,
		// rideEventRepo: rideEventRepo,
		outboxRepo: outboxRepo,

		wsHub: wsHub,
	}
}

func (s *service) HandleRideStatus(ctx context.Context, msg models.RideStatus) error {
	driverStatusToRide := models.DriverStatusToRide{
		DriverID:  msg.DriverID,
		Status:    string(models.DriverStatusEN_ROUTE),
		RideID:    msg.RideID,
		Timestamp: time.Now(),
	}

	payload, err := json.Marshal(driverStatusToRide)
	if err != nil {
	}

	routingKey := fmt.Sprintf("driver.status.%s", msg.DriverID)
	outbox := models.OutboxEvent{
		EventType:  string(models.DriverStatusEN_ROUTE),
		RoutingKey: routingKey,
		Payload:    payload,
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// TODO: Update driver status
	// internal, not found
	_, err = s.driverRepo.UpdateDriverStatus(ctx, tx, msg.DriverID, string(models.DriverStatusEN_ROUTE))
	if err != nil {
		return err
	}

	// TODO: get ride info
	// internal, not found
	pickupLocation, err := s.coordinatesRepo.GetPickupLocationByRideID(ctx, tx, msg.RideID)
	if err != nil {
		return err
	}

	// TODO: insert outbox about status driver
	if err = s.outboxRepo.InsertOutboxEvent(ctx, tx, outbox); err != nil {
		return err
	}

	if err = tx.Commit(); err != nil {
		return err
	}

	rideDetails := models.MsgToDriverRideDetails{
		Type:   "ride_details",
		RideID: msg.RideID,
		PickupLocation: models.Location{
			Lat:     pickupLocation.Lat,
			Lon:     pickupLocation.Lon,
			Address: pickupLocation.Address,
		},
	}

	m, err := json.Marshal(rideDetails)
	if err != nil {
		return err
	}

	// TODO: send to driver
	if err = s.wsHub.SendToDriver(msg.DriverID, m); err != nil {
		s.log.Error("error to send ride details to driver", slog.String("driver_id", msg.DriverID), slog.Any("error", err))
	}

	return nil
}
