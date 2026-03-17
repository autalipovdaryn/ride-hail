package ride

import (
	"context"
	"database/sql"
	"fmt"

	"ride-service/internal/models"
)

type rideRepository struct {
	DB *sql.DB
}

func NewRideRepository(db *sql.DB) *rideRepository {
	return &rideRepository{
		DB: db,
	}
}

func (r *rideRepository) CreateRide(ctx context.Context, tx *sql.Tx, ride models.Ride) (string, error) {
	const op = "repository.ride.CreateRide"
	stmt := `
	INSERT INTO rides (ride_number, passenger_id, vehicle_type, status, priority, estimated_fare, pickup_coordinate_id, destination_coordinate_id, distance_km, duration_minutes)
	VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
	RETURNING id
	`

	var id string

	if err := tx.QueryRowContext(
		ctx,
		stmt,
		ride.RideNumber,
		ride.PassengerID,
		ride.Type,
		ride.Status,
		ride.Priority,
		ride.EstimatedFare,
		ride.PickupCoordinateID,
		ride.DestinationCoordinateID,
		ride.DistanceKM,
		ride.DurationMinutes,
	).Scan(&id); err != nil {
		return "", fmt.Errorf("%s: %w", op, err)
	}

	return id, nil
}
