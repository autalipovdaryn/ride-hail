package coordinates

import (
	"context"
	"database/sql"
	"fmt"

	"ride-service/internal/models"
)

type coordinateRepository struct {
	DB *sql.DB
}

func NewCoordinatesRepository(db *sql.DB) *coordinateRepository {
	return &coordinateRepository{DB: db}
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
