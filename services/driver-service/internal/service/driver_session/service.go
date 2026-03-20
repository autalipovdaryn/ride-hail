package driversession

import (
	"context"
	"database/sql"
	"driver-service/internal/models"
	"fmt"
)

type driverRepository interface {
	UpdateDriverStatus(ctx context.Context, tx *sql.Tx, driverId string, status string) (string, error)
}

type sessionRepository interface {
	StartSession(ctx context.Context, tx *sql.Tx, driverId string) (string, error)
	StopSession(ctx context.Context, tx *sql.Tx, driverId string) (models.Session, error)
}

type coordinateRepository interface {
	SetCoordinates(ctx context.Context, tx *sql.Tx, c models.Coordinates) (string, error)
	UpdateCoordinatesToNotCurrent(ctx context.Context, tx *sql.Tx, driverId string) error
}

type service struct {
	db             *sql.DB
	driverRepo     driverRepository
	sessionRepo    sessionRepository
	coordinateRepo coordinateRepository
}

func NewService(db *sql.DB, driverRepo driverRepository, sessionRepo sessionRepository, coordinateRepo coordinateRepository) *service {
	return &service{
		db:             db,
		driverRepo:     driverRepo,
		sessionRepo:    sessionRepo,
		coordinateRepo: coordinateRepo,
	}
}

func (s *service) Offline(ctx context.Context, driverId string) (models.Session, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return models.Session{}, fmt.Errorf("begin tx in online error: %w", err)
	}
	defer tx.Rollback()

	_, err = s.driverRepo.UpdateDriverStatus(ctx, tx, driverId, string(models.DriverStatusOFFLINE))
	if err != nil {
		return models.Session{}, err
	}

	session, err := s.sessionRepo.StopSession(ctx, tx, driverId)
	if err != nil {
		return models.Session{}, err
	}

	if err = s.coordinateRepo.UpdateCoordinatesToNotCurrent(ctx, tx, driverId); err != nil {
		return models.Session{}, err
	}

	if err = tx.Commit(); err != nil {
		return models.Session{}, fmt.Errorf("commit online error: %w", err)
	}

	duration := session.EndedAt.Sub(session.StartedAt)
	session.DurationHours = duration.Hours()

	return session, nil
}

func (s *service) Online(ctx context.Context, driverId string, lat, lon float64) (string, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return "", fmt.Errorf("begin tx in online error: %w", err)
	}
	defer tx.Rollback()

	_, err = s.driverRepo.UpdateDriverStatus(ctx, tx, driverId, string(models.DriverStatusAVAILABLE))
	if err != nil {
		return "", err
	}

	sessionId, err := s.sessionRepo.StartSession(ctx, tx, driverId)
	if err != nil {
		return "", err
	}

	c := models.Coordinates{
		EntityID:   driverId,
		EntityType: models.EntityTypeDriver,
		Address:    "",
		Latitude:   lat,
		Longitude:  lon,

		IsCurrent: true,
	}

	_, err = s.coordinateRepo.SetCoordinates(ctx, tx, c)
	if err != nil {
		return "", err
	}

	if err = tx.Commit(); err != nil {
		return "", fmt.Errorf("commit online error: %w", err)
	}

	return sessionId, nil

}
