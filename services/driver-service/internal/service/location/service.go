package location

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"time"

	errs "driver-service/internal/errors"
	"driver-service/internal/models"
)

type coordinateRepository interface {
	GetCurrentCoordinates(ctx context.Context, tx *sql.Tx, driverId string) (*models.Coordinates, error)
	SetCoordinates(ctx context.Context, tx *sql.Tx, c models.Coordinates) (string, error)
	UpdateCoordinatesToNotCurrent(ctx context.Context, tx *sql.Tx, driverId string) error
}

type locationRepository interface {
	SetLocationHistory(ctx context.Context, tx *sql.Tx, location models.LocationHistory) (string, error)
}

type locationOutboxRepository interface {
	InsertOutboxEvent(ctx context.Context, tx *sql.Tx, event models.OutboxEvent) error
}

type service struct {
	db *sql.DB
	// driverRepo     driverRepository
	// sessionRepo    sessionRepository
	coordinateRepo coordinateRepository
	locationRepo   locationRepository

	locationOutboxRepo locationOutboxRepository
}

func NewService(db *sql.DB, coordinateRepo coordinateRepository, locationRepo locationRepository, locationOutboxRepo locationOutboxRepository) *service {
	return &service{
		db: db,
		// driverRepo:     driverRepo,
		// sessionRepo:    sessionRepo,
		coordinateRepo:     coordinateRepo,
		locationRepo:       locationRepo,
		locationOutboxRepo: locationOutboxRepo,
	}
}

func (s *service) UpdateDriverLocationWS(ctx context.Context, driverId, rideId string, lat, lon, acc, speed, headingDegrees float64) (string, error) {
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{
		Isolation: sql.LevelReadCommitted,
	})
	if err != nil {
		return "", fmt.Errorf("begin tx in online error: %w", err)
	}
	defer tx.Rollback()

	// internal
	current, err := s.coordinateRepo.GetCurrentCoordinates(ctx, tx, driverId)
	if err != nil {
		return "", err
	}

	if current != nil {
		dist := distanceMeters(
			current.Latitude,
			current.Longitude,
			lat,
			lon,
		)

		if dist < 5 {
			// ignore update
			return current.ID, nil
		}
	}

	// internal
	if err := s.coordinateRepo.UpdateCoordinatesToNotCurrent(ctx, tx, driverId); err != nil {
		return "", err
	}

	c := models.Coordinates{
		EntityID:   driverId,
		EntityType: models.EntityTypeDriver,

		Address:   "",
		Latitude:  lat,
		Longitude: lon,
		IsCurrent: true,
	}

	// internal
	coordinateId, err := s.coordinateRepo.SetCoordinates(ctx, tx, c)
	if err != nil {
		if errors.Is(err, errs.ErrDuplicateCurrentLocation) {
			current, err := s.coordinateRepo.GetCurrentCoordinates(ctx, tx, driverId)
			if err != nil {
				return "", err
			}

			if current != nil {
				return current.ID, nil
			}
		}
		return "", err
	}

	// TODO: add in location history
	location := models.LocationHistory{
		CoordinateID: coordinateId,
		DriverID:     driverId,

		Latitude:       lat,
		Longitude:      lon,
		AccuracyMeters: acc,
		SpeedKMH:       speed,
		HeadingDegrees: headingDegrees,
		RecordedAt:     time.Now(),
		RideID:         &rideId,
	}
	_, err = s.locationRepo.SetLocationHistory(ctx, tx, location)
	if err != nil {
		return "", err
	}

	p := models.LocationFanoutMsg{
		DriverID: driverId,
		RideID:   rideId,
		Location: models.Location{
			Lat: lat,
			Lon: lon,
		},
		SpeedKMH:       speed,
		HeadingDegrees: headingDegrees,
		Timestamp:      time.Now(),
	}

	payload, err := json.Marshal(p)
	if err != nil {
		return "", err
	}

	// TODO: location fanout
	event := models.OutboxEvent{
		EventType: "location_update",
		Payload:   payload,
	}
	if err = s.locationOutboxRepo.InsertOutboxEvent(context.Background(), tx, event); err != nil {
		return "", err
	}

	if err = tx.Commit(); err != nil {
		return "", fmt.Errorf("commit online error: %w", err)
	}

	return coordinateId, nil
}

func (s *service) UpdateDriverLocationApi(ctx context.Context, driverId string, lat, lon, acc, speed, headingDegrees float64) (string, error) {
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{
		Isolation: sql.LevelReadCommitted,
	})
	if err != nil {
		return "", fmt.Errorf("begin tx in online error: %w", err)
	}
	defer tx.Rollback()

	current, err := s.coordinateRepo.GetCurrentCoordinates(ctx, tx, driverId)
	if err != nil {
		return "", err
	}

	if current != nil {
		dist := distanceMeters(
			current.Latitude,
			current.Longitude,
			lat,
			lon,
		)

		if dist < 5 {
			// ignore update
			return current.ID, nil
		}
	}

	if err := s.coordinateRepo.UpdateCoordinatesToNotCurrent(ctx, tx, driverId); err != nil {
		return "", err
	}

	c := models.Coordinates{
		EntityID:   driverId,
		EntityType: models.EntityTypeDriver,

		Address:   "",
		Latitude:  lat,
		Longitude: lon,
		IsCurrent: true,
	}
	coordinateId, err := s.coordinateRepo.SetCoordinates(ctx, tx, c)
	if err != nil {
		if errors.Is(err, errs.ErrDuplicateCurrentLocation) {
			current, err := s.coordinateRepo.GetCurrentCoordinates(ctx, tx, driverId)
			if err != nil {
				return "", err
			}

			if current != nil {
				return current.ID, nil
			}
		}
		return "", err
	}

	// TODO: add in location history
	location := models.LocationHistory{
		CoordinateID: coordinateId,
		DriverID:     driverId,

		Latitude:       lat,
		Longitude:      lon,
		AccuracyMeters: acc,
		SpeedKMH:       speed,
		HeadingDegrees: headingDegrees,
		RecordedAt:     time.Now(),
		RideID:         nil,
	}
	_, err = s.locationRepo.SetLocationHistory(ctx, tx, location)
	if err != nil {
		return "", err
	}

	if err = tx.Commit(); err != nil {
		return "", fmt.Errorf("commit online error: %w", err)
	}

	return coordinateId, nil
}

func distanceMeters(lat1, lon1, lat2, lon2 float64) float64 {
	const earthRadius = 6371000 // meters

	dLat := toRadians(lat2 - lat1)
	dLon := toRadians(lon2 - lon1)

	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(toRadians(lat1))*
			math.Cos(toRadians(lat2))*
			math.Sin(dLon/2)*math.Sin(dLon/2)

	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))

	return earthRadius * c
}

func toRadians(deg float64) float64 {
	return deg * math.Pi / 180
}
