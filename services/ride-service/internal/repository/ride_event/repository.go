package rideevent

import (
	"context"
	"database/sql"
	"fmt"

	"ride-service/internal/models"
)

type rideEventRepository struct {
	DB *sql.DB
}

func NewRideEventRepository(db *sql.DB) *rideEventRepository {
	return &rideEventRepository{DB: db}
}

func (r *rideEventRepository) SetRideEvent(ctx context.Context, tx *sql.Tx, rideEvent models.RideEvent) error {
	const op = "repository.rideevent.SetRideEvent"

	stmt := `
	INSERT INTO ride_events (ride_id, event_type, event_data)
	VALUES ($1, $2, $3);
	`

	_, err := tx.ExecContext(ctx, stmt, rideEvent.RideID, rideEvent.Type, rideEvent.EventData)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}
