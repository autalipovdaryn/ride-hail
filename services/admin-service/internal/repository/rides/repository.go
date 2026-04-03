package rides

import (
	"admin-service/internal/models"
	"context"
	"database/sql"
)

type repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *repository {
	return &repository{
		db: db,
	}
}

func (r *repository) GetActiveRidesCount(ctx context.Context) (int, error) {

	const query = `
SELECT COUNT(*)
FROM rides
WHERE status IN (
	'REQUESTED',
	'MATCHED',
	'EN_ROUTE',
	'ARRIVED',
	'IN_PROGRESS'
)
`

	var count int

	err := r.db.QueryRowContext(ctx, query).Scan(&count)
	if err != nil {
		return 0, err
	}

	return count, nil
}

func (r *repository) GetActiveRides(
	ctx context.Context,
	page, pageSize int,
) ([]models.ActiveRide, error) {

	offset := (page - 1) * pageSize

	const query = `
SELECT
	r.id,
	r.ride_number,
	r.status,
	r.passenger_id,
	r.driver_id,
	pickup.address,
	dest.address,
	r.started_at,
	r.started_at + (r.duration_minutes || ' minutes')::interval,
	c.latitude,
	c.longitude,
	COALESCE(r.distance_km * 0.5, 0),
	COALESCE(r.distance_km * 0.5, 0)

FROM rides r

LEFT JOIN coordinates pickup 
	ON r.pickup_coordinate_id = pickup.id

LEFT JOIN coordinates dest 
	ON r.destination_coordinate_id = dest.id

LEFT JOIN coordinates c 
	ON c.entity_id = r.driver_id
	AND c.entity_type = 'driver'
	AND c.is_current = true

WHERE r.status IN (
	'REQUESTED',
	'MATCHED',
	'EN_ROUTE',
	'ARRIVED',
	'IN_PROGRESS'
)

ORDER BY r.created_at DESC
LIMIT $1 OFFSET $2
`

	rows, err := r.db.QueryContext(ctx, query, pageSize, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var rides []models.ActiveRide

	for rows.Next() {
		var ride models.ActiveRide

		err := rows.Scan(
			&ride.RideID,
			&ride.RideNumber,
			&ride.Status,
			&ride.PassengerID,
			&ride.DriverID,
			&ride.PickupAddress,
			&ride.DestinationAddress,
			&ride.StartedAt,
			&ride.EstimatedCompletion,
			&ride.CurrentDriverLocation.Latitude,
			&ride.CurrentDriverLocation.Longitude,
			&ride.DistanceCompletedKM,
			&ride.DistanceRemainingKM,
		)

		if err != nil {
			return nil, err
		}

		rides = append(rides, ride)
	}

	return rides, nil
}
