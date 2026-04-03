package drivers

import (
	"context"
	"database/sql"
	"encoding/json"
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

func (r *repository) SetFinalFare(
	ctx context.Context,
	tx *sql.Tx,
	rideID string,
	finalFare int64,
) error {
	const op = "repository.rides.SetFinalFare"

	stmt := `
	UPDATE rides
	SET final_fare = $2
	WHERE id = $1;
	`

	res, err := tx.ExecContext(ctx, stmt, rideID, finalFare)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	rows, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	if rows == 0 {
		return fmt.Errorf("%s: %w", op, errs.ErrNotFound)
	}

	return nil
}

func (r *repository) CheckRideForArrived(
	ctx context.Context,
	tx *sql.Tx,
	rideID string,
	driverID string,
) error {
	const op = "repository.rides.CheckRideForArrived"

	stmt := `
	SELECT 1
	FROM rides
	WHERE id = $1
	AND driver_id = $2
	AND status = 'EN_ROUTE'
	LIMIT 1;
	`

	var exists int
	err := tx.QueryRowContext(ctx, stmt, rideID, driverID).Scan(&exists)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("%s: %w", op, errs.ErrNotFound)
		}
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (r *repository) CheckRideForStart(
	ctx context.Context,
	tx *sql.Tx,
	rideID string,
	driverID string,
) error {
	const op = "repository.rides.CheckRideForStart"

	stmt := `
	SELECT 1
	FROM rides
	WHERE id = $1
	AND driver_id = $2
	AND status = 'ARRIVED'
	LIMIT 1;
	`

	var exists int
	err := tx.QueryRowContext(ctx, stmt, rideID, driverID).Scan(&exists)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("%s: %w", op, errs.ErrNotFound)
		}
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (r *repository) GetVehicleTypeFromRides(ctx context.Context, tx *sql.Tx, rideID string) (string, error) {
	const op = "repository.drivers.GetVehicleTypeFromRides"

	stmt := `	
	SELECT vehicle_type 
	FROM rides
	WHERE id = $1;
	`

	var rideType string

	if err := tx.QueryRowContext(ctx, stmt, rideID).Scan(&rideType); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", fmt.Errorf("%s: %w", op, errs.ErrNotFound)
		}
		return "", fmt.Errorf("%s: %w", op, err)
	}

	return rideType, nil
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

func (r *repository) Driver(ctx context.Context, tx *sql.Tx, driverID string) (models.Drivers, error) {
	const op = "repository.drivers.Driver"

	stmt := `
	SELECT id, rating, vehicle_attrs, license_number, vehicle_type, total_rides, total_earnings, status, is_verified
	FROM drivers WHERE id = $1;
	`

	var vehicleAttrsJSON []byte
	var vehicleTypeStr string
	var statusStr string

	var driver models.Drivers

	if err := tx.QueryRowContext(ctx, stmt, driverID).Scan(
		&driver.ID,
		&driver.Rating,
		&vehicleAttrsJSON,
		&driver.LicenseNumber,
		&vehicleTypeStr,
		&driver.TotalRides,
		&driver.TotalEarnings,
		&statusStr,
		&driver.IsVerified,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return models.Drivers{}, fmt.Errorf("%s: %w", op, errs.ErrNotFound)
		}
		return models.Drivers{}, fmt.Errorf("%s: %w", op, err)
	}

	vt, err := models.ParseVehicleType(vehicleTypeStr)
	if err != nil {
		return models.Drivers{}, fmt.Errorf("%s: %w", op, err)
	}
	driver.VehicleType = vt

	ds, err := models.ParseDriverStatus(statusStr)
	if err != nil {
		return models.Drivers{}, fmt.Errorf("%s: %w", op, err)
	}

	driver.Status = ds

	if err := json.Unmarshal(vehicleAttrsJSON, &driver.VehicleAttrs); err != nil {
		return models.Drivers{}, fmt.Errorf("%s: %w", op, err)
	}

	return driver, nil
}

func (r *repository) GetDriverStatus(ctx context.Context, tx *sql.Tx, driverID string) (string, error) {
	const op = "repository.drivers.GetDriverStatus"

	stmt := `
	SELECT status FROM drivers
	WHERE id = $1;
	`

	var status string
	if err := tx.QueryRowContext(ctx, stmt, driverID).Scan(&status); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", fmt.Errorf("%s: %w", op, errs.ErrNotFound)
		}
		return "", fmt.Errorf("%s: %w", op, err)
	}

	return status, nil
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

	vehicleJSON, err := json.Marshal(driver.VehicleAttrs)
	if err != nil {
		return "", fmt.Errorf("%s: %w", op, err)
	}

	var id string
	if err := tx.QueryRowContext(
		ctx,
		stmt,
		driver.ID,
		driver.LicenseNumber,
		driver.VehicleType,
		vehicleJSON,
		driver.Status,
	).Scan(&id); err != nil {
		return "", fmt.Errorf("%s: %w", op, err)
	}

	return id, nil
}
