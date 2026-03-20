package location

import (
	"context"
	"database/sql"
	"driver-service/internal/models"
	"fmt"
	"time"
)

type coordinateRepository interface {
	SetCoordinates(ctx context.Context, tx *sql.Tx, c models.Coordinates) (string, error)
	UpdateCoordinatesToNotCurrent(ctx context.Context, tx *sql.Tx, driverId string) error
}

type locationRepository interface {
	SetLocationHistory(ctx context.Context, tx *sql.Tx, location models.Location) (string, error)
}

type service struct {
	db *sql.DB
	// driverRepo     driverRepository
	// sessionRepo    sessionRepository
	coordinateRepo coordinateRepository
	locationRepo   locationRepository
}

func NewService(db *sql.DB, coordinateRepo coordinateRepository, locationRepo locationRepository) *service {
	return &service{
		db: db,
		// driverRepo:     driverRepo,
		// sessionRepo:    sessionRepo,
		coordinateRepo: coordinateRepo,
		locationRepo:   locationRepo,
	}
}

func (s *service) UpdateDriverLocation(ctx context.Context, driverId string, lat, lon, acc, speed, headingDegrees float64) (string, error) {

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return "", fmt.Errorf("begin tx in online error: %w", err)
	}
	defer tx.Rollback()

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
		return "", err
	}

	// TODO: add in location history
	location := models.Location{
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
