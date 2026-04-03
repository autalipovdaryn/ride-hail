package location

import (
	"context"
	"database/sql"
	"encoding/json"
	"log/slog"
	"math"
	"time"

	"ride-service/internal/models"
	"ride-service/internal/ws"
)

type coordinateRepository interface {
	GetPickupLocationByRideID(
		ctx context.Context,
		tx *sql.Tx,
		rideID string,
	) (models.Location, error)
}

type rideRepository interface {
	PassengerIDRideStatus(ctx context.Context, tx *sql.Tx, rideID string) (passengerID string, status string, err error)
}

type service struct {
	db  *sql.DB
	log *slog.Logger

	coordinateRepo coordinateRepository
	rideRepo       rideRepository

	wsHub *ws.Hub
}

func NewService(db *sql.DB, wsHub *ws.Hub, coordinateRepo coordinateRepository, rideRepo rideRepository, log *slog.Logger) *service {
	return &service{
		db:             db,
		log:            log,
		coordinateRepo: coordinateRepo,
		rideRepo:       rideRepo,
		wsHub:          wsHub,
	}
}

// type LocationUpdate struct {
// 	DriverID       string    `json:"driver_id"`
// 	RideID         string    `json:"ride_id"`
// 	Location       Location  `json:"location"`
// 	SpeedKMH       float64   `json:"speed_kmh"`
// 	HeadingDegrees float64   `json:"heading_degrees"`
// 	Timestamp      time.Time `json:"timestamp"`
// }

func (s *service) HandleLocationUpdate(ctx context.Context, msg models.LocationUpdate) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// internal, not found
	passengerID, rideStatus, err := s.rideRepo.PassengerIDRideStatus(ctx, tx, msg.RideID)
	if err != nil {
		return err
	}

	if rideStatus == string(models.RideStatusCOMPLETED) || rideStatus == string(models.RideStatusCANCELLED) {
		return nil
	}

	// internal not found
	pickup, err := s.coordinateRepo.GetPickupLocationByRideID(ctx, tx, msg.RideID)
	if err != nil {
		return err
	}

	if err = tx.Commit(); err != nil {
		return err
	}

	distance := distanceKM(
		msg.Location.Lat,
		msg.Location.Lon,
		pickup.Lat,
		pickup.Lon,
	)

	var eta time.Time

	if msg.SpeedKMH > 0 {
		hours := distance / msg.SpeedKMH
		eta = time.Now().Add(time.Duration(hours * float64(time.Hour)))
	}

	message := models.LocationUpdateMsgToPassenger{
		Type:   "driver_location_update",
		RideID: msg.RideID,
		DriverLocation: models.Location{
			Lat: msg.Location.Lat,
			Lon: msg.Location.Lon,
		},
		EstimatedArrival:   eta,
		DistanceToPickupKM: distance,
	}

	m, err := json.Marshal(message)
	if err != nil {
		return err
	}

	if err = s.wsHub.SendToPassenger(passengerID, m); err != nil {
		s.log.Error("passenger is not connected", slog.String("passenger_id", passengerID), slog.Any("error", err))
	}

	return nil
}

func distanceKM(lat1, lon1, lat2, lon2 float64) float64 {
	const earthRadius = 6371 // km

	dLat := toRad(lat2 - lat1)
	dLon := toRad(lon2 - lon1)

	lat1 = toRad(lat1)
	lat2 = toRad(lat2)

	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Sin(dLon/2)*math.Sin(dLon/2)*math.Cos(lat1)*math.Cos(lat2)

	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))

	return earthRadius * c
}

func toRad(deg float64) float64 {
	return deg * math.Pi / 180
}

// To Passenger - Location Update:

// {
//   "type": "driver_location_update",
//   "ride_id": "550e8400-e29b-41d4-a716-446655440000",
//   "driver_location": {
//     "lat": 43.236,
//     "lng": 76.886
//   },
//   "estimated_arrival": "2024-12-16T10:34:00Z",
//   "distance_to_pickup_km": 1.2
// }
