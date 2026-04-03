package matchtimeout

import (
	"context"
	"database/sql"
	"encoding/json"
	"log/slog"
	"time"

	"ride-service/internal/models"
	"ride-service/internal/ws"
)

type rideRepository interface {
	GetExpiredRides(ctx context.Context, tx *sql.Tx) ([]models.Ride, error)
	CancelRide(ctx context.Context, tx *sql.Tx, rideID string, reason string) error
}

type coordinateRepository interface {
	DisableCoordinates(ctx context.Context, tx *sql.Tx, coordinatesID string) error
}

type eventRepository interface {
	SetRideEvent(ctx context.Context, tx *sql.Tx, rideEvent models.RideEvent) error
}

type matchTimeoutWorker struct {
	db             *sql.DB
	rideRepo       rideRepository
	coordinateRepo coordinateRepository
	eventRepo      eventRepository

	interval time.Duration

	hub *ws.Hub
	log *slog.Logger
}

type errMessage struct {
	Type       string `json:"type"`
	Message    string `json:"message"`
	RideNumber string `json:"ride_number,omitempty"`
}

type notification struct {
	PassengerID string
	RideNumber  string
}

func NewWorker(db *sql.DB, rideRepo rideRepository, coordinateRepo coordinateRepository, eventRepo eventRepository, interval time.Duration, log *slog.Logger, hub *ws.Hub) *matchTimeoutWorker {
	return &matchTimeoutWorker{
		db:             db,
		rideRepo:       rideRepo,
		coordinateRepo: coordinateRepo,
		eventRepo:      eventRepo,
		interval:       interval,
		log:            log,
		hub:            hub,
	}
}

func (w *matchTimeoutWorker) Start(ctx context.Context) {
	ticker := time.NewTicker(w.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			w.checkTimeouts(ctx)
		case <-ctx.Done():
			return
		}
	}
}

func (w *matchTimeoutWorker) checkTimeouts(ctx context.Context) {
	tx, err := w.db.BeginTx(ctx, nil)
	if err != nil {
		w.log.Error("begin transaction in timeout worker error", slog.Any("error", err))
		return
	}
	defer tx.Rollback()

	rides, err := w.rideRepo.GetExpiredRides(ctx, tx)
	if err != nil {
		w.log.Error("timeout worker error", slog.Any("error", err))
		return
	}

	if len(rides) == 0 {
		return
	}

	notifications := make([]notification, 0, 100)

	for _, ride := range rides {
		err := w.rideRepo.CancelRide(ctx, tx, ride.ID, "no drivers found")
		if err != nil {
			w.log.Error("cancel ride error", slog.String("ride_id", ride.ID), slog.Any("error", err))
		}

		n := notification{
			PassengerID: ride.PassengerID,
			RideNumber:  ride.RideNumber,
		}

		notifications = append(notifications, n)

		if err = w.coordinateRepo.DisableCoordinates(ctx, tx, ride.PickupCoordinateID); err != nil {
			w.log.Error("error to disable coordinate", slog.String("pickup_coordinate_id", ride.PickupCoordinateID), slog.String("ride_id", ride.ID), slog.Any("error", err))
		}

		if err = w.coordinateRepo.DisableCoordinates(ctx, tx, ride.DestinationCoordinateID); err != nil {
			w.log.Error("error to disable coordinate", slog.String("destination_coordinate_id", ride.DestinationCoordinateID), slog.String("ride_id", ride.ID), slog.Any("error", err))
		}

		body, err := json.Marshal(map[string]string{"status": models.EventTypeRIDE_CANCELLED})
		if err != nil {
			w.log.Error("error to marshal event data", slog.String("ride_id", ride.ID), slog.Any("error", err))
		}

		event := models.RideEvent{
			RideID:    ride.ID,
			Type:      models.EventTypeRIDE_CANCELLED,
			EventData: body,
		}
		if err = w.eventRepo.SetRideEvent(ctx, tx, event); err != nil {
			w.log.Error("error to set ride event", slog.String("ride_id", ride.ID), slog.Any("error", err))
		}
	}

	if err := tx.Commit(); err != nil {
		w.log.Error("commit transaction in timeout worker error", slog.Any("error", err))
	}

	for _, n := range notifications {

		m, err := json.Marshal(errMessage{
			Type:       "ride_cancel",
			Message:    "no drivers",
			RideNumber: n.RideNumber,
		})
		if err != nil {
			w.log.Error("error to marshal error message to passenger", slog.Any("error", err))
		}

		if err = w.hub.SendToPassenger(n.PassengerID, m); err != nil {
			w.log.Error("error to send message to passenger", slog.String("passenger_id", n.PassengerID), slog.String("ride_number", n.RideNumber), slog.Any("error", err))
		}
	}
}
