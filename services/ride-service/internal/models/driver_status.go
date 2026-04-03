package models

import "time"

type DriverStatus struct {
	DriverID  string       `json:"driver_id"`
	Status    driverStatus `json:"status"`
	RideID    string       `json:"ride_id"`
	Timestamp time.Time    `json:"timestamp"`
	FinalFare float64      `json:"final_fare,omitempty"`
}

type driverStatus string

const (
	DriverStatusAVAILABLE driverStatus = "AVAILABLE"
	DriverStatusOFFLINE   driverStatus = "OFFLINE"
	DriverStatusBUSY      driverStatus = "BUSY"
	DriverStatusEN_ROUTE  driverStatus = "EN_ROUTE"
	DriverStatusARRIVED   driverStatus = "ARRIVED"
)
