package coordinates

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	errs "driver-service/internal/errors"
	"driver-service/internal/models"

	"github.com/jackc/pgx/v5/pgconn"
)

type coordinateRepository struct {
	DB *sql.DB
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		return pgErr.Code == "23505"
	}
	return false
}

func NewCoordinatesRepository(db *sql.DB) *coordinateRepository {
	return &coordinateRepository{DB: db}
}

func (r *coordinateRepository) GetPickupLocationByRideID(
	ctx context.Context,
	tx *sql.Tx,
	rideID string,
) (models.Location, error) {

	const op = "repository.coordinates.GetPickupLocationByRideID"

	stmt := `
	SELECT c.latitude, c.longitude, c.address
	FROM coordinates c
	JOIN rides r ON r.pickup_coordinate_id = c.id
	WHERE r.id = $1
	AND c.is_current = true
	`

	var location models.Location

	if err := tx.QueryRowContext(ctx, stmt, rideID).
		Scan(&location.Lat, &location.Lon, &location.Address); err != nil {

		if errors.Is(err, sql.ErrNoRows) {
			return models.Location{}, fmt.Errorf("%s: %w", op, errs.ErrNotFound)
		}

		return models.Location{}, fmt.Errorf("%s: %w", op, err)
	}

	return location, nil
}

func (r *coordinateRepository) GetCurrentCoordinates(
	ctx context.Context,
	tx *sql.Tx,
	driverId string,
) (*models.Coordinates, error) {

	const op = "repository.coordinates.GetCurrentCoordinates"

	stmt := `
    SELECT id, latitude, longitude
    FROM coordinates
    WHERE entity_id = $1
      AND entity_type = 'driver'
      AND is_current = true
    LIMIT 1;
    `

	var c models.Coordinates

	err := tx.QueryRowContext(ctx, stmt, driverId).
		Scan(&c.ID, &c.Latitude, &c.Longitude)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return &c, nil
}

func (r *coordinateRepository) UpdateCoordinatesToNotCurrent(ctx context.Context, tx *sql.Tx, driverId string) error {
	const op = "repository.Coordinates.UpdateCoordinatesToNotCurrent"
	stmt := `
	UPDATE coordinates
	SET is_current = false
	WHERE entity_id = $1 AND is_current = true AND entity_type = 'driver';
	`

	_, err := tx.ExecContext(ctx, stmt, driverId)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	// rows, err := res.RowsAffected()
	// if err != nil {
	// 	return fmt.Errorf("%s: %w", op, err)
	// }

	// if rows == 0 {
	// 	return fmt.Errorf("%s: %w", op, errs.ErrInvalidRequest)
	// }

	return nil
}

func (r *coordinateRepository) SetCoordinates(ctx context.Context, tx *sql.Tx, c models.Coordinates) (string, error) {
	const op = "repository.Coordinates.SetCoordinates"
	stmt := `
	INSERT INTO coordinates (entity_id, entity_type, address, latitude, longitude)
	VALUES ($1, $2, $3, $4, $5)
	RETURNING id;
	`

	var id string

	if err := tx.QueryRowContext(
		ctx,
		stmt,
		c.EntityID,
		c.EntityType,
		c.Address,
		c.Latitude,
		c.Longitude,
	).Scan(&id); err != nil {
		if isUniqueViolation(err) {
			return "", errs.ErrDuplicateCurrentLocation
		}
		return "", fmt.Errorf("%s: %w", op, err)
	}

	return id, nil
}
