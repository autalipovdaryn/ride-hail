package overview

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

func (r *repository) GetMetrics(ctx context.Context) (models.Metrics, error) {
	const query = `
SELECT
	-- active rides
	(SELECT COUNT(*) 
	 FROM rides 
	 WHERE status IN ('REQUESTED','MATCHED','EN_ROUTE','ARRIVED','IN_PROGRESS')),

	-- available drivers
	(SELECT COUNT(*) 
	 FROM drivers 
	 WHERE status = 'AVAILABLE'),

	-- busy drivers
	(SELECT COUNT(*) 
	 FROM drivers 
	 WHERE status IN ('BUSY','EN_ROUTE','ARRIVED')),

	-- total rides today
	(SELECT COUNT(*) 
	 FROM rides 
	 WHERE created_at >= CURRENT_DATE),

	-- total revenue today
	(SELECT COALESCE(SUM(final_fare),0) 
	 FROM rides 
	 WHERE status = 'COMPLETED'
	 AND completed_at >= CURRENT_DATE),

	-- avg wait time
	(SELECT COALESCE(
		AVG(EXTRACT(EPOCH FROM (matched_at - requested_at))/60),0)
	 FROM rides
	 WHERE matched_at IS NOT NULL
	 AND requested_at >= CURRENT_DATE),

	-- avg ride duration
	(SELECT COALESCE(
		AVG(EXTRACT(EPOCH FROM (completed_at - started_at))/60),0)
	 FROM rides
	 WHERE completed_at IS NOT NULL
	 AND started_at >= CURRENT_DATE),

	-- cancellation rate
	(SELECT COALESCE(
		COUNT(*) FILTER (WHERE status='CANCELLED')::float /
		NULLIF(COUNT(*),0),0)
	 FROM rides
	 WHERE created_at >= CURRENT_DATE)
`

	var m models.Metrics

	err := r.db.QueryRowContext(ctx, query).Scan(
		&m.ActiveRides,
		&m.AvailableDrivers,
		&m.BusyDrivers,
		&m.TotalRidesToday,
		&m.TotalRevenueToday,
		&m.AverageWaitTimeMinutes,
		&m.AverageRideDurationMinutes,
		&m.CancellationRate,
	)

	if err != nil {
		return models.Metrics{}, err
	}

	return m, nil
}

func (r *repository) GetDriverDistribution(ctx context.Context) (map[string]int, error) {
	const query = `
SELECT vehicle_type, COUNT(*)
FROM drivers
WHERE status = 'AVAILABLE'
GROUP BY vehicle_type
`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make(map[string]int)

	for rows.Next() {
		var vehicleType string
		var count int

		if err := rows.Scan(&vehicleType, &count); err != nil {
			return nil, err
		}

		result[vehicleType] = count
	}

	return result, nil
}

func (r *repository) GetHotspots(ctx context.Context) ([]models.Hotspot, error) {
	const query = `
SELECT 
	address,
	COUNT(*) FILTER (WHERE entity_type = 'passenger') AS active_rides,
	COUNT(*) FILTER (WHERE entity_type = 'driver') AS waiting_drivers
FROM coordinates
WHERE is_current = true
GROUP BY address
ORDER BY active_rides DESC
LIMIT 5
`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var hotspots []models.Hotspot

	for rows.Next() {
		var h models.Hotspot

		err := rows.Scan(
			&h.Location,
			&h.ActiveRides,
			&h.WaitingDrivers,
		)

		if err != nil {
			return nil, err
		}

		hotspots = append(hotspots, h)
	}

	return hotspots, nil
}
