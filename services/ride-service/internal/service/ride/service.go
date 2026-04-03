package ride

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"math"

	errs "ride-service/internal/errors"
	"ride-service/internal/models"
)

type outboxRepository interface {
	InsertOutboxEvent(ctx context.Context, tx *sql.Tx, event models.OutboxEvent) error
}

type numberRepository interface {
	GetRideNumber(ctx context.Context, tx *sql.Tx) (string, error)
}

type eventRepository interface {
	SetRideEvent(ctx context.Context, tx *sql.Tx, rideEvent models.RideEvent) error
}

type userRepository interface {
	GetUserByID(ctx context.Context, tx *sql.Tx, id string) (models.User, error)
}

type coordinateRepository interface {
	SetCoordinates(ctx context.Context, tx *sql.Tx, c models.Coordinates) (string, error)
}

type rideRepository interface {
	PassengerIDRideStatus(ctx context.Context, tx *sql.Tx, rideID string) (passengerID string, status string, err error)
	CancelRide(ctx context.Context, tx *sql.Tx, rideID string, reason string) error
	CreateRide(ctx context.Context, tx *sql.Tx, ride models.Ride) (string, error)
}

type service struct {
	db             *sql.DB
	rideNumberRepo numberRepository
	eventRepo      eventRepository
	userRepo       userRepository
	coordinateRepo coordinateRepository
	rideRepo       rideRepository
	outboxRepo     outboxRepository
}

func NewService(db *sql.DB, rideNumberRepo numberRepository, eventRepo eventRepository, userRepo userRepository, coordinateRepo coordinateRepository, rideRepo rideRepository, outboxRepo outboxRepository) *service {
	return &service{
		db:             db,
		rideNumberRepo: rideNumberRepo,
		eventRepo:      eventRepo,
		userRepo:       userRepo,
		coordinateRepo: coordinateRepo,
		rideRepo:       rideRepo,
		outboxRepo:     outboxRepo,
	}
}

func (s *service) CancelRide(ctx context.Context, rideID string, reason string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	_, status, err := s.rideRepo.PassengerIDRideStatus(ctx, tx, rideID)
	if err != nil {
		return err
	}

	if status != string(models.RideStatusREQUESTED) {
		return errs.ErrCanNotCancelRide
	}

	if err = s.rideRepo.CancelRide(ctx, tx, rideID, reason); err != nil {
		return err
	}

	return nil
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
}, reqId string,
) (models.Ride, error) {
	vType, err := models.ParseVehicleType(req.RideType)
	if err != nil {
		return models.Ride{}, err
	}

	distanceKm := Haversine(req.PickupLatitude, req.PickupLongitude, req.DestinationLatitude, req.DestinationLongitude)

	durationMin := CalculateDurationMinutes(distanceKm, 40)

	floatFare := CalculateFare(distanceKm, durationMin, req.RideType)
	intFare := fareToInt(floatFare)

	priority := SetPriority(intFare)

	pickupCoordinate := models.Coordinates{
		EntityID:   req.PassengerID,
		EntityType: models.EntityTypePassenger,
		Address:    req.PickupAddress,
		Latitude:   req.PickupLatitude,
		Longitude:  req.PickupLongitude,
		IsCurrent:  true,
	}

	destinationCoordinate := models.Coordinates{
		EntityID:   req.PassengerID,
		EntityType: models.EntityTypePassenger,
		Address:    req.DestinationAddress,
		Latitude:   req.DestinationLatitude,
		Longitude:  req.DestinationLongitude,
		IsCurrent:  true,
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return models.Ride{}, err
	}
	defer tx.Rollback()

	rideNumber, err := s.rideNumberRepo.GetRideNumber(ctx, tx)
	if err != nil {
		return models.Ride{}, err
	}

	_, err = s.userRepo.GetUserByID(ctx, tx, req.PassengerID)
	if err != nil {
		return models.Ride{}, err
	}

	pickupCoordinatesId, err := s.coordinateRepo.SetCoordinates(ctx, tx, pickupCoordinate)
	if err != nil {
		return models.Ride{}, err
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

		EstimatedFare:   intFare,
		DistanceKM:      distanceKm,
		DurationMinutes: durationMin,

		PickupCoordinateID:      pickupCoordinatesId,
		DestinationCoordinateID: destinationCoordinateId,
	}

	rideId, err := s.rideRepo.CreateRide(ctx, tx, ride)
	if err != nil {
		return models.Ride{}, err
	}

	eventData, err := json.Marshal(map[string]string{"status": models.EventTypeRIDE_REQUESTED})
	if err != nil {
		return models.Ride{}, err
	}

	event := models.RideEvent{
		RideID:    rideId,
		Type:      models.EventTypeRIDE_REQUESTED,
		EventData: eventData,
	}

	if err = s.eventRepo.SetRideEvent(ctx, tx, event); err != nil {
		return models.Ride{}, err
	}

	msg := models.MsgRideTopic{
		RideID:     rideId,
		RideNumber: rideNumber,
		PickupLocation: models.Location{
			Lat:     req.PickupLatitude,
			Lon:     req.PickupLongitude,
			Address: req.PickupAddress,
		},
		DistanceLocation: models.Location{
			Lat:     req.DestinationLatitude,
			Lon:     req.DestinationLongitude,
			Address: req.DestinationAddress,
		},
		RideType:       req.RideType,
		EstimatedFare:  floatFare,
		DistanceKM:     ride.DistanceKM,
		TimeoutSeconds: 30,
		CorrelationId:  reqId,
	}

	body, err := json.Marshal(msg)
	if err != nil {
		return models.Ride{}, err
	}
	outboxEvent := models.OutboxEvent{
		EventType:  models.EventTypeRIDE_REQUESTED,
		RoutingKey: fmt.Sprintf("ride.request.%v", ride.Type),
		Payload:    body,
		Status:     "PENDING",
	}
	if err = s.outboxRepo.InsertOutboxEvent(ctx, tx, outboxEvent); err != nil {
		return models.Ride{}, err
	}

	if err = tx.Commit(); err != nil {
		return models.Ride{}, err
	}

	ride.ID = rideId

	return ride, nil
}

type msgRideTopic struct {
	RideID           string   `json:"ride_id"`
	RideNumber       string   `json:"ride_number"`
	PickupLocation   location `json:"pickup_location"`
	DistanceLocation location `json:"destination_location"`
	RideType         string   `json:"ride_type"`
	EstimatedFare    float64  `json:"estimated_fare"`
	DistanceKM       float64  `json:"max_distance_km"`
	TimeoutSeconds   int8     `json:"timeout_seconds"`
	CorrelationId    string   `json:"correlation_id"`
}

type location struct {
	Lat     float64 `json:"lat"`
	Lon     float64 `json:"lng"`
	Address string  `json:"address"`
}

/*












 */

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

func CalculateFare(distanceKm float64, durationMin float64, rideType string) float64 {
	var base, perKm, perMin float64

	switch rideType {
	case "ECONOMY":
		base, perKm, perMin = 500, 100, 50
	case "PREMIUM":
		base, perKm, perMin = 800, 120, 60
	case "XL":
		base, perKm, perMin = 1000, 150, 75
	}
	var fare float64
	fare = base + (distanceKm * perKm) + (durationMin * perMin)

	return fare
}

func fareToInt(price float64) int64 {
	// if math.IsNaN(price) || math.IsInf(price, 0) {
	// 	return 0, errors.New("invalid fare")
	// }
	return int64(math.Round(price * 100))
}
