package ride

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"math"
	"time"

	errs "driver-service/internal/errors"
	"driver-service/internal/models"
)

const platformCommission = 0.2

type driverRepository interface {
	GetDriverStatus(ctx context.Context, tx *sql.Tx, driverID string) (string, error)
	UpdateDriverStatus(ctx context.Context, tx *sql.Tx, driverId string, status string) (string, error)

	GetVehicleTypeFromRides(ctx context.Context, tx *sql.Tx, rideID string) (string, error)

	SetFinalFare(
		ctx context.Context,
		tx *sql.Tx,
		rideID string,
		finalFare int64,
	) error

	CheckRideForStart(
		ctx context.Context,
		tx *sql.Tx,
		rideID string,
		driverID string,
	) error

	CheckRideForArrived(
		ctx context.Context,
		tx *sql.Tx,
		rideID string,
		driverID string,
	) error
}

type sessionRepository interface {
	UpdateSessionStats(
		ctx context.Context,
		tx *sql.Tx,
		driverID string,
		earnings int64,
	) error
}

type outboxRepository interface {
	InsertOutboxEvent(ctx context.Context, tx *sql.Tx, event models.OutboxEvent) error
}

type service struct {
	db          *sql.DB
	outboxRepo  outboxRepository
	driverRepo  driverRepository
	sessionRepo sessionRepository
}

func NewService(db *sql.DB, outboxRepo outboxRepository, driverRepo driverRepository, sessionRepo sessionRepository) *service {
	return &service{
		db:          db,
		outboxRepo:  outboxRepo,
		driverRepo:  driverRepo,
		sessionRepo: sessionRepo,
	}
}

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

func CalculateDriverEarnings(fare float64) float64 {
	return fare * (1 - platformCommission)
}

func (s *service) CompleteRide(ctx context.Context, driverID, rideID string, distanceKM, durationMin float64) (float64, error) {
	driverStatusToRide := models.DriverStatusToRide{
		DriverID:  driverID,
		Status:    string(models.DriverStatusAVAILABLE),
		RideID:    rideID,
		Timestamp: time.Now(),
	}

	payload, err := json.Marshal(driverStatusToRide)
	if err != nil {
	}

	routingKey := fmt.Sprintf("driver.status.%s", driverID)
	outbox := models.OutboxEvent{
		EventType:  string(models.DriverStatusAVAILABLE),
		RoutingKey: routingKey,
		Payload:    payload,
	}

	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{
		Isolation: sql.LevelReadCommitted,
	})
	if err != nil {
		return 0, err
	}
	defer func() {
		_ = tx.Rollback()
	}()

	// TODO: get driver status
	// internal, not found
	driverStatus, err := s.driverRepo.GetDriverStatus(ctx, tx, driverID)
	if err != nil {
		return 0, err
	}

	// invalid driver status
	if driverStatus != string(models.DriverStatusBUSY) {
		return 0, errs.ErrInvalidDriverStatus
	}

	// internal not found
	_, err = s.driverRepo.UpdateDriverStatus(ctx, tx, driverID, string(models.DriverStatusAVAILABLE))
	if err != nil {
		return 0, err
	}

	// internal
	if err = s.outboxRepo.InsertOutboxEvent(ctx, tx, outbox); err != nil {
		return 0, err
	}

	// internal, not found
	vt, err := s.driverRepo.GetVehicleTypeFromRides(ctx, tx, rideID)
	if err != nil {
		return 0, err
	}

	floatFare := CalculateFare(distanceKM, durationMin, vt)

	driverEarningsFloat := CalculateDriverEarnings(floatFare)

	// TODO: fare to int
	driverEarningsInt := fareToInt(driverEarningsFloat)

	intFare := fareToInt(floatFare)

	// TODO: add to session
	if err = s.sessionRepo.UpdateSessionStats(ctx, tx, driverID, driverEarningsInt); err != nil {
		return 0, err
	}

	if err = s.driverRepo.SetFinalFare(ctx, tx, rideID, intFare); err != nil {
		return 0, err
	}

	if err = tx.Commit(); err != nil {
		return 0, err
	}

	return driverEarningsFloat, nil
}

func (s *service) StartRide(ctx context.Context, driverID, rideID string) error {
	driverStatusToRide := models.DriverStatusToRide{
		DriverID:  driverID,
		Status:    string(models.DriverStatusBUSY),
		RideID:    rideID,
		Timestamp: time.Now(),
	}

	payload, err := json.Marshal(driverStatusToRide)
	if err != nil {
	}

	routingKey := fmt.Sprintf("driver.status.%s", driverID)
	outbox := models.OutboxEvent{
		EventType:  string(models.DriverStatusBUSY),
		RoutingKey: routingKey,
		Payload:    payload,
	}

	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{
		Isolation: sql.LevelReadCommitted,
	})
	if err != nil {
		return err
	}
	defer func() {
		_ = tx.Rollback()
	}()

	if err = s.driverRepo.CheckRideForStart(ctx, tx, rideID, driverID); err != nil {
		return err
	}

	// internal, not found
	driverStatus, err := s.driverRepo.GetDriverStatus(ctx, tx, driverID)
	if err != nil {
		return err
	}

	// invalid driver status
	if driverStatus != string(models.DriverStatusARRIVED) {
		return errs.ErrInvalidDriverStatus
	}

	// internal not found
	_, err = s.driverRepo.UpdateDriverStatus(ctx, tx, driverID, string(models.DriverStatusBUSY))
	if err != nil {
		return err
	}

	// internal
	if err = s.outboxRepo.InsertOutboxEvent(ctx, tx, outbox); err != nil {
		return err
	}

	if err = tx.Commit(); err != nil {
		return err
	}

	return nil
}

func (s *service) DriverArrived(ctx context.Context, driverID, rideID string) error {
	driverStatusToRide := models.DriverStatusToRide{
		DriverID:  driverID,
		Status:    string(models.DriverStatusARRIVED),
		RideID:    rideID,
		Timestamp: time.Now(),
	}

	payload, err := json.Marshal(driverStatusToRide)
	if err != nil {
	}

	routingKey := fmt.Sprintf("driver.status.%s", driverID)
	outbox := models.OutboxEvent{
		EventType:  string(models.DriverStatusARRIVED),
		RoutingKey: routingKey,
		Payload:    payload,
	}

	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{
		Isolation: sql.LevelReadCommitted,
	})
	if err != nil {
		return err
	}
	defer func() {
		_ = tx.Rollback()
	}()

	if err = s.driverRepo.CheckRideForArrived(ctx, tx, rideID, driverID); err != nil {
		return err
	}

	// internal, not found
	driverStatus, err := s.driverRepo.GetDriverStatus(ctx, tx, driverID)
	if err != nil {
		return err
	}

	// invalid driver status
	if driverStatus != string(models.DriverStatusEN_ROUTE) {
		return errs.ErrInvalidDriverStatus
	}

	// internal not found
	_, err = s.driverRepo.UpdateDriverStatus(ctx, tx, driverID, string(models.DriverStatusARRIVED))
	if err != nil {
		return err
	}

	// internal
	if err = s.outboxRepo.InsertOutboxEvent(ctx, tx, outbox); err != nil {
		return err
	}

	if err = tx.Commit(); err != nil {
		return err
	}

	return nil
}
