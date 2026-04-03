package locationhistory

import (
	"context"
	"database/sql"
	"fmt"

	"driver-service/internal/models"
)

type repository struct {
	DB *sql.DB
}

func NewRepository(db *sql.DB) *repository {
	return &repository{DB: db}
}

func (r *repository) SetLocationHistory(ctx context.Context, tx *sql.Tx, location models.LocationHistory) (string, error) {
	const op = "repository.Location.SetLocationHistory"

	stmt := `
	INSERT INTO location_history (coordinate_id, driver_id, latitude, longitude, accuracy_meters, speed_kmh, heading_degrees, ride_id)
	VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	RETURNING id;
	`
	// var rideId any
	// if location.RideID != nil {
	// 	rideId = *location.RideID
	// } else {
	// 	rideId = nil
	// }

	var locationHistoryId string

	if err := tx.QueryRowContext(
		ctx,
		stmt,
		location.CoordinateID,
		location.DriverID,
		location.Latitude,
		location.Longitude,
		location.AccuracyMeters,
		location.SpeedKMH,
		location.HeadingDegrees,
		location.RideID,
	).Scan(&locationHistoryId); err != nil {
		return "", fmt.Errorf("%s: %w", op, err)
	}

	return locationHistoryId, nil
}
