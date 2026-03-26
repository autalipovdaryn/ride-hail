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

func (r *repository) FindNearbyDrivers(
	ctx context.Context,
	lat float64,
	lon float64,
	vehicleType string,
) ([]models.NearbyDriver, error) {

	const op = "repository.Driver.FindNearbyDrivers"

	query := `
	SELECT 
		d.id, 
		u.email, 
		d.rating, 
		c.latitude, 
		c.longitude,
		ST_Distance(
			ST_MakePoint(c.longitude, c.latitude)::geography,
			ST_MakePoint($1, $2)::geography
		) / 1000 as distance_km
	FROM drivers d
	JOIN users u ON d.id = u.id
	JOIN coordinates c ON c.entity_id = d.id
		AND c.entity_type = 'driver'
		AND c.is_current = true
	WHERE d.status = 'AVAILABLE'
		AND d.vehicle_type = $3
		AND ST_DWithin(
			ST_MakePoint(c.longitude, c.latitude)::geography,
			ST_MakePoint($1, $2)::geography,
			5000
		)
	ORDER BY distance_km, d.rating DESC
	LIMIT 10;
	`

	rows, err := r.DB.QueryContext(ctx, query, lon, lat, vehicleType)
	if err != nil {
		return nil, fmt.Errorf("%s: query error: %w", op, err)
	}
	defer rows.Close()

	var drivers []models.NearbyDriver

	for rows.Next() {
		var d models.NearbyDriver

		err := rows.Scan(
			&d.ID,
			&d.Email,
			&d.Rating,
			&d.Latitude,
			&d.Longitude,
			&d.DistanceKm,
		)
		if err != nil {
			return nil, fmt.Errorf("%s: scan error: %w", op, err)
		}

		drivers = append(drivers, d)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: rows error: %w", op, err)
	}

	return drivers, nil
}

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
