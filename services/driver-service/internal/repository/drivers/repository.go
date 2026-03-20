package drivers

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	errs "driver-service/internal/errors"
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

// func (r *repository) FindAvailableDrivers(ctx context.Context) (models.Drivers) {}

func (r *repository) UpdateDriverStatus(ctx context.Context, tx *sql.Tx, driverId string, status string) (string, error) {
	const op = "repository.drivers.UpdateDriverStatus"

	stmt := `
	UPDATE drivers
	SET status = $2
	WHERE id = $1 AND status != $2
	RETURNING id; 
	`

	var id string
	if err := tx.QueryRowContext(ctx, stmt, driverId, status).Scan(&id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", fmt.Errorf("%s: %w", op, errs.ErrNotFound)
		}
		return "", fmt.Errorf("%s: %w", op, err)
	}

	return id, nil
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
