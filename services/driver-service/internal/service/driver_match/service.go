package drivermatch

import (
	"context"
	"database/sql"
	errs "driver-service/internal/errors"
	"driver-service/internal/models"
	"fmt"
)

type driverRepository interface {
	FindNearbyDrivers(ctx context.Context, lat float64, lon float64, vehicleType string) ([]models.NearbyDriver, error)
}

type wsHub interface {
	SendToPassenger(passengerID string, msg []byte) error
}

type service struct {
	db         *sql.DB
	driverRepo driverRepository
	ws         wsHub
}

func NewService(db *sql.DB, driverRepo driverRepository, ws wsHub) *service {
	return &service{
		db:         db,
		driverRepo: driverRepo,
		ws:         ws,
	}
}

func (s *service) MatchDriver(ctx context.Context, lat float64, lon float64, vehicleType string, rideId string, correlationId string) error {

	// TODO: FindNearbyDrivers(ctx context.Context, lat float64, lon float64, vehicleType string) ([]models.NearbyDriver, error)
	drivers, err := s.driverRepo.FindNearbyDrivers(ctx, lat, lon, vehicleType)
	if err != nil {
		return err
	}

	// if no drivers: log no drivers and return
	if len(drivers) == 0 {
		return errs.ErrNoDrivers
	}

	// TODO: Marshal message to drivers

	for i, driver := range drivers {
		// TODO: WebSocket ride offer to 10 drivers
		// s.ws.SendToPassenger(driver.ID)
		fmt.Printf("idx: %d, driver: %v\n", i, driver)
	}

	return errs.ErrNoDrivers

	// TODO: handle answer
	// start loop to 10 drivers
	// if accept {
	// publish to  driver_topic exchange → driver.response.{ride_id} accept=true
	// return
	// }
	// if !accept {
	//	log no drivers and return
	// }

}
