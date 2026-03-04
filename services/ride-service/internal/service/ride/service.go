package ride

import (
	"context"
	"database/sql"
	"math"
	"ride-service/internal/models"
)

type numberRepository interface {
	GetRideNumber(ctx context.Context, tx *sql.Tx) (string, error)
}

type coordinateRepository interface {
	SetCoordinates(ctx context.Context, tx *sql.Tx, c models.Coordinates) (string, error)
}

type rideRepository interface {
	CreateRide(ctx context.Context, tx *sql.Tx, ride models.Ride) (string, error)
}

type service struct {
	db             *sql.DB
	rideNumberRepo numberRepository
	coordinateRepo coordinateRepository
	rideRepo       rideRepository
}

func NewService(db *sql.DB, rideNumberRepo numberRepository, coordinateRepo coordinateRepository, rideRepo rideRepository) *service {
	return &service{
		db:             db,
		rideNumberRepo: rideNumberRepo,
		coordinateRepo: coordinateRepo,
		rideRepo:       rideRepo,
	}
}

func (s *service) CreateRide(ctx context.Context, req struct {
	PassengerID          string  `json:"passenger_id"`
	PickupLatitude       float64 `json:"pickup_latitude"`
	PickupLongitude      float64 `json:"pickup_longitude"`
	PickupAddress        string  `json:"pickup_address"`
	DestinationLatitude  float64 `json:"destination_latitude"`
	DestinationLongitude float64 `json:"destination_longitude"`
	DestinationAddress   string  `json:"destination_address"`
	RideType             string  `json:"ride_type"`
}) (models.Ride, error) {

	vType, err := models.ParseVehicleType(req.RideType)
	if err != nil {
		return models.Ride{}, err
	}

	distanceKm := Haversine(req.PickupLatitude, req.PickupLongitude, req.DestinationLatitude, req.DestinationLongitude)

	durationMin := CalculateDurationMinutes(distanceKm, 40)

	fare := CalculateFare(distanceKm, durationMin, req.RideType)

	priority := SetPriority(fare)

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return models.Ride{}, err
	}
	defer tx.Rollback()

	rideNumber, err := s.rideNumberRepo.GetRideNumber(ctx, tx)
	if err != nil {
		return models.Ride{}, err
	}

	pickupCoordinate := models.Coordinates{
		EntityID:   req.PassengerID,
		EntityType: models.EntityTypePassenger,
		Address:    req.PickupAddress,
		Latitude:   req.PickupLatitude,
		Longitude:  req.PickupLongitude,
		IsCurrent:  true,
	}

	pickupCoordinatesId, err := s.coordinateRepo.SetCoordinates(ctx, tx, pickupCoordinate)
	if err != nil {
		return models.Ride{}, err
	}
	destinationCoordinate := models.Coordinates{
		EntityID:   req.PassengerID,
		EntityType: models.EntityTypePassenger,
		Address:    req.DestinationAddress,
		Latitude:   req.DestinationLatitude,
		Longitude:  req.DestinationLongitude,
		IsCurrent:  true,
	}
	destinationCoordinateId, err := s.coordinateRepo.SetCoordinates(ctx, tx, destinationCoordinate)
	if err != nil {
		return models.Ride{}, err
	}

	ride := models.Ride{
		RideNumber: rideNumber,

		PassengerID: req.PassengerID,

		Type:     vType,
		Status:   models.RideStatusREQUESTED,
		Priority: priority,

		EstimatedFare:   fare,
		DistanceKM:      distanceKm,
		DurationMinutes: durationMin,

		PickupCoordinateID:      pickupCoordinatesId,
		DestinationCoordinateID: destinationCoordinateId,
	}

	rideId, err := s.rideRepo.CreateRide(ctx, tx, ride)
	if err != nil {
		return models.Ride{}, err
	}

	if err = tx.Commit(); err != nil {
		return models.Ride{}, err
	}

	ride.ID = rideId

	return ride, nil
}

func SetPriority(fare int64) int {
	switch {
	case fare > 5000:
		return 10
	case fare > 2500:
		return 5
	default:
		return 1
	}
}

/*



 */

const EarthRadiusKm = 6371

func toRadians(deg float64) float64 {
	return deg * math.Pi / 180
}

func Haversine(lat1, lon1, lat2, lon2 float64) float64 {
	// Перевод в радианы
	lat1Rad := toRadians(lat1)
	lon1Rad := toRadians(lon1)
	lat2Rad := toRadians(lat2)
	lon2Rad := toRadians(lon2)

	// Разницы
	dLat := lat2Rad - lat1Rad
	dLon := lon2Rad - lon1Rad

	// Формула Haversine
	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(lat1Rad)*math.Cos(lat2Rad)*
			math.Sin(dLon/2)*math.Sin(dLon/2)

	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
	haversineDistance := EarthRadiusKm * c
	realDistance := haversineDistance * 1.2 // +20% поправка на дороги
	return realDistance
}

/*



 */

// CalculateDurationMinutes считает время в минутах
func CalculateDurationMinutes(distanceKm float64, speedKmh float64) float64 {
	if speedKmh <= 0 {
		return 0
	}

	durationHours := distanceKm / speedKmh
	return durationHours * 60
}

/*



 */

func CalculateFare(distanceKm float64, durationMin float64, rideType string) int64 {
	var base, perKm, perMin float64

	switch rideType {
	case "ECONOMY":
		base, perKm, perMin = 500, 100, 50
	case "PREMIUM":
		base, perKm, perMin = 800, 120, 60
	case "XL":
		base, perKm, perMin = 1000, 150, 75
	}

	fare := base + (distanceKm * perKm) + (durationMin * perMin)

	return fareToInt(fare)
}
func fareToInt(price float64) int64 {
	// if math.IsNaN(price) || math.IsInf(price, 0) {
	// 	return 0, errors.New("invalid fare")
	// }
	return int64(math.Round(price * 100))
}
