package ride

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	errs "ride-service/internal/errors"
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

func (r *rideRepository) PassengerIDRideStatus(ctx context.Context, tx *sql.Tx, rideID string) (passengerID string, status string, err error) {
	const op = "repository.rides.PassengerID"

	stmt := `
	SELECT passenger_id, status FROM rides
	WHERE id = $1;
	`

	err = tx.QueryRowContext(ctx, stmt, rideID).Scan(&passengerID, &status)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", "", fmt.Errorf("%s: %w", op, errs.ErrNotFound)
		}
		return "", "", fmt.Errorf("%s: %w", op, err)
	}
	return passengerID, status, nil

}

func (r *rideRepository) CompleteRide(ctx context.Context, tx *sql.Tx, rideID string) (passengerID string, rideNumber string, err error) {
	const op = "repository.rides.CompleteRide"

	stmt := `
UPDATE rides
SET status = 'COMPLETED',
	completed_at = NOW()
WHERE id = $1
AND status = 'IN_PROGRESS'
RETURNING passenger_id, ride_number;
`

	err = tx.QueryRowContext(ctx, stmt, rideID).Scan(&passengerID, &rideNumber)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", "", fmt.Errorf("%s: %w", op, errs.ErrNotFound)
		}
		return "", "", fmt.Errorf("%s: %w", op, err)
	}
	return passengerID, rideNumber, nil
}

func (r *rideRepository) StartRide(ctx context.Context, tx *sql.Tx, rideID string) (passengerID string, rideNumber string, err error) {
	const op = "repository.rides.StartRide"

	stmt := `
UPDATE rides
SET status = 'IN_PROGRESS',
	started_at = NOW()
WHERE id = $1
AND status = 'ARRIVED'
RETURNING passenger_id, ride_number;
`

	err = tx.QueryRowContext(ctx, stmt, rideID).Scan(&passengerID, &rideNumber)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", "", fmt.Errorf("%s: %w", op, errs.ErrNotFound)
		}
		return "", "", fmt.Errorf("%s: %w", op, err)
	}
	return passengerID, rideNumber, nil
}

func (r *rideRepository) ArrivedRide(ctx context.Context, tx *sql.Tx, rideID string) (passengerID string, rideNumber string, err error) {
	const op = "repository.rides.ArrivedRide"

	stmt := `
UPDATE rides
SET status = 'ARRIVED',
arrived_at = NOW()
WHERE id = $1
AND status = 'EN_ROUTE'
RETURNING passenger_id, ride_number;
`

	err = tx.QueryRowContext(ctx, stmt, rideID).Scan(&passengerID, &rideNumber)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", "", fmt.Errorf("%s: %w", op, errs.ErrNotFound)
		}
		return "", "", fmt.Errorf("%s: %w", op, err)
	}
	return passengerID, rideNumber, nil
}

func (r *rideRepository) EnRouteRide(ctx context.Context, tx *sql.Tx, rideID string) (passengerID string, rideNumber string, err error) {
	const op = "repository.rides.EnRouteRide"

	stmt := `
UPDATE rides
SET status = 'EN_ROUTE'
WHERE id = $1
AND status = 'MATCHED'
RETURNING passenger_id, ride_number;
`

	err = tx.QueryRowContext(ctx, stmt, rideID).Scan(&passengerID, &rideNumber)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", "", fmt.Errorf("%s: %w", op, errs.ErrNotFound)
		}
		return "", "", fmt.Errorf("%s: %w", op, err)
	}
	return passengerID, rideNumber, nil
}

func (r *rideRepository) MatchRide(ctx context.Context, tx *sql.Tx, rideID, driverID string) (passengerID string, rideNumber string, err error) {
	const op = "repository.rides.MatchRide"

	stmt := `
UPDATE rides
SET status = 'MATCHED',
	matched_at = NOW(),
	driver_id = $2
WHERE id = $1
AND status = 'REQUESTED'
RETURNING passenger_id, ride_number;
`

	err = tx.QueryRowContext(ctx, stmt, rideID, driverID).Scan(&passengerID, &rideNumber)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", "", fmt.Errorf("%s: %w", op, errs.ErrNotFound)
		}
		return "", "", fmt.Errorf("%s: %w", op, err)
	}
	return passengerID, rideNumber, nil
}

func (r *rideRepository) GetExpiredRides(ctx context.Context, tx *sql.Tx) ([]models.Ride, error) {
	const op = "repository.rides.GetExpiredRides"
	stmt := `
SELECT id, ride_number, passenger_id, pickup_coordinate_id, destination_coordinate_id
FROM rides
WHERE status = 'REQUESTED'
AND created_at <= NOW() - INTERVAL '2 minutes'
FOR UPDATE SKIP LOCKED
LIMIT 100
`

	rows, err := tx.QueryContext(ctx, stmt)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	defer rows.Close()

	var rides []models.Ride

	for rows.Next() {
		var ride models.Ride
		if err := rows.Scan(
			&ride.ID,
			&ride.RideNumber,
			&ride.PassengerID,
			&ride.PickupCoordinateID,
			&ride.DestinationCoordinateID,
		); err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}
		rides = append(rides, ride)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return rides, nil
}

func (r *rideRepository) CancelRide(ctx context.Context, tx *sql.Tx, rideID string, reason string) error {
	const op = "repository.rides.CancelRide"
	stmt := `
UPDATE rides
SET status = 'CANCELLED',
	cancelled_at = NOW(),
	cancellation_reason = $2
WHERE id = $1
AND status = 'REQUESTED'
RETURNING id;
`

	var id string
	err := tx.QueryRowContext(ctx, stmt, rideID, reason).Scan(&id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("%s: %w", op, errs.ErrNotFound)
		}
		return fmt.Errorf("%s: %w", op, err)
	}
	return nil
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
