package drivers

import (
	"context"
	"database/sql"
	"fmt"

	"driver-service/internal/models"
)

type repository struct {
	DB *sql.DB
}

func NewDriversRepository(db *sql.DB) *repository {
	return &repository{
		DB: db,
	}
}

func (r *repository) CreateDriver(ctx context.Context, tx *sql.Tx, driver models.Drivers) (string, error) {
	const op = "repository.drivers.CreateDriver"

	stmt := `
	INSERT INTO drivers (id, license_number, vehicle_type, vehicle_attrs, status)
	VALUES ($1, $2, $3, $4, $5)
	RETURNING id;
	`

	var id string
	if err := tx.QueryRowContext(
		ctx,
		stmt,
		driver.ID,
		driver.LicenseNumber,
		driver.Rate,
		driver.VehicleAttrs,
		driver.Status,
	).Scan(&id); err != nil {
		return "", fmt.Errorf("%s: %w", op, err)
	}

	return id, nil
}
