package coordinates

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	errs "ride-service/internal/errors"
	"ride-service/internal/models"
)

type coordinateRepository struct {
	DB *sql.DB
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

func (r *coordinateRepository) DisableCoordinates(ctx context.Context, tx *sql.Tx, coordinatesID string) error {
	const op = "repository.Coordinates.DisableCoordinates"

	stmt := `
	UPDATE coordinates
	SET is_current = false
	WHERE id = $1
	RETURNING id;
	`

	var id string
	err := tx.QueryRowContext(ctx, stmt, coordinatesID).Scan(&id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("%s: %w", op, errs.ErrNotFound)
		}
		return fmt.Errorf("%s: %w", op, err)
	}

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
		return "", fmt.Errorf("%s: %w", op, err)
	}

	return id, nil
}
