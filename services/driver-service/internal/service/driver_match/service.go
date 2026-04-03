package drivermatch

import (
	"context"
	"database/sql"
	errs "driver-service/internal/errors"
	"driver-service/internal/models"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"sync"
	"time"
)

const platformCommission = 0.2

type driverRepository interface {
	FindNearbyDrivers(ctx context.Context, lat float64, lon float64, vehicleType string) ([]models.NearbyDriver, error)
	Driver(ctx context.Context, tx *sql.Tx, driverID string) (models.Drivers, error)
	UpdateDriverStatus(ctx context.Context, tx *sql.Tx, driverId string, status string) (string, error)
}

type wsHub interface {
	SendToDriver(passengerID string, msg []byte) error
}

type outboxRepository interface {
	InsertOutboxEvent(ctx context.Context, tx *sql.Tx, event models.OutboxEvent) error
}

type service struct {
	db         *sql.DB
	driverRepo driverRepository
	ws         wsHub
	outboxRepo outboxRepository
	log        *slog.Logger
	// CheckTTLofRide map[string]time.Time
	mu    sync.RWMutex
	rides sync.Map
}

func NewService(db *sql.DB, driverRepo driverRepository, ws wsHub, outboxRepo outboxRepository, log *slog.Logger) *service {
	return &service{
		db:         db,
		driverRepo: driverRepo,
		ws:         ws,
		outboxRepo: outboxRepo,
		log:        log,
		// CheckTTLofRide: make(map[string]time.Time, 1000),
		rides: sync.Map{},
	}
}

const (
	RideSearching = "searching"
	RideAccepted  = "accepted"
	RideExpired   = "expired"
)

type RideOffer struct {
	mu        sync.Mutex
	Status    string
	ExpiresAt time.Time
}

func (s *service) HandleDriverResponse(driverID string, msg []byte) error {
	// TODO: handle response

	var msgFromDriver models.MsgFromDriver

	if err := json.Unmarshal(msg, &msgFromDriver); err != nil {
		return errs.ErrInvalidMessageFormat
	}

	if !msgFromDriver.Accepted {
		return nil
	}

	value, ok := s.rides.Load(msgFromDriver.RideID)
	if !ok {
		return errs.ErrCanNotAcceptRide
	}

	ride := value.(*RideOffer)
	ride.mu.Lock()

	if ride.Status != RideSearching {
		ride.mu.Unlock()
		return errs.ErrCanNotAcceptRide
	}

	if time.Now().After(ride.ExpiresAt) {
		ride.mu.Unlock()
		return errs.ErrCanNotAcceptRide
	}

	ride.Status = RideAccepted

	ride.mu.Unlock()

	tx, err := s.db.Begin()
	if err != nil {
		ride.Status = RideSearching
		return err
	}
	defer tx.Rollback()

	s.rides.Delete(msgFromDriver.RideID)

	driver, err := s.driverRepo.Driver(context.Background(), tx, driverID)
	if err != nil {
		return err
	}

	var response = models.DriverResponseToRide{
		RideID:   msgFromDriver.RideID,
		DriverID: driver.ID,
		Accepted: msgFromDriver.Accepted,
		//EstimatedArrivalMinutes: ,
		DriverLocation: msgFromDriver.CurrentLocation,
		DriverInfo: models.DriverInformation{
			Rating:       driver.Rating,
			VehicleAttrs: driver.VehicleAttrs,
		},
		CorrelationID: msgFromDriver.CorrelationID,
	}

	resp, err := json.Marshal(response)
	if err != nil {
		return err
	}

	routingKey := fmt.Sprintf("driver.response.%s", msgFromDriver.RideID)

	outbox := models.OutboxEvent{
		EventType:  "driver accepted ride",
		RoutingKey: routingKey,
		Payload:    resp,
		Status:     models.OutboxEventStatusPENDING,
	}

	if err = s.outboxRepo.InsertOutboxEvent(context.Background(), tx, outbox); err != nil {
		return err
	}

	// // TODO: update driver status to in_route
	// s.driverRepo.UpdateDriverStatus(context.Background(), tx, driverID, string(models.DriverStatusEN_ROUTE))

	// publish to  driver_topic exchange → driver.response.{ride_id} accept=true

	if err = tx.Commit(); err != nil {
		return err
	}

	return nil

}

func (s *service) MatchDriver(ctx context.Context, msgDriverMatch models.MsgDriverMatch) error {

	drivers, err := s.driverRepo.FindNearbyDrivers(ctx, msgDriverMatch.PickupLocation.Lat, msgDriverMatch.PickupLocation.Lon, msgDriverMatch.RideType)
	if err != nil {
		return err
	}

	if len(drivers) == 0 {
		return errs.ErrNoDrivers
	}

	driverEarnings := CalculateDriverEarnings(msgDriverMatch.EstimatedFare)

	expiresAt := time.Now().Add(30 * time.Second)

	var msgToDrivers = models.MsgToDriver{
		Type:             "ride_offer",
		RideID:           msgDriverMatch.RideID,
		RideNumber:       msgDriverMatch.RideNumber,
		PickupLocation:   msgDriverMatch.PickupLocation,
		DistanceLocation: msgDriverMatch.DistanceLocation,

		EstimatedFare:  msgDriverMatch.EstimatedFare,
		DriverEarnings: driverEarnings,

		ExpiresAt: expiresAt,

		CorrelationID: msgDriverMatch.CorrelationId,
	}

	msg, err := json.Marshal(msgToDrivers)
	if err != nil {
		return err
	}

	offer := &RideOffer{
		Status:    RideSearching,
		ExpiresAt: expiresAt,
	}

	s.rides.Store(msgToDrivers.RideID, offer)

	go s.cleanupRide(msgToDrivers.RideID, offer.ExpiresAt)
	wg := sync.WaitGroup{}

	for _, driver := range drivers {
		wg.Add(1)

		go func(driver models.NearbyDriver) {
			defer wg.Done()

			if err := s.ws.SendToDriver(driver.ID, msg); err != nil {
				s.log.Error("driver is not connected", slog.String("driver_id", driver.ID), slog.Any("error", err))
				return
			}

		}(driver)
	}

	wg.Wait()

	return nil

}

func (s *service) cleanupRide(rideID string, expiresAt time.Time) {
	timer := time.NewTimer(time.Until(expiresAt))
	defer timer.Stop()

	<-timer.C

	s.rides.Delete(rideID)
}

func fareToInt(price float64) (int64, error) {
	if math.IsNaN(price) || math.IsInf(price, 0) {
		return 0, errors.New("invalid fare")
	}
	return int64(math.Round(price * 100)), nil
}

func CalculateDriverEarnings(fare float64) float64 {
	return fare * (1 - platformCommission)
}
