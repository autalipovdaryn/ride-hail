package coordinates

import (
	"context"
	"database/sql"
	"fmt"

	errs "driver-service/internal/errors"
	"driver-service/internal/models"
)

type coordinateRepository struct {
	DB *sql.DB
}

func NewCoordinatesRepository(db *sql.DB) *coordinateRepository {
	return &coordinateRepository{DB: db}
}

func (r *coordinateRepository) UpdateCoordinatesToNotCurrent(ctx context.Context, tx *sql.Tx, driverId string) error {
	const op = "repository.Coordinates.UpdateCoordinatesToNotCurrent"
	stmt := `
	UPDATE coordinates
	SET is_current = false
	WHERE entity_id = $1 AND is_current = true AND entity_type = 'driver';
	`

	res, err := tx.ExecContext(ctx, stmt, driverId)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	if rows == 0 {
		return fmt.Errorf("%s: %w", op, errs.ErrInvalidRequest)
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
