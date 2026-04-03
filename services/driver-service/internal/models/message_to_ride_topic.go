package models

import "time"

type DriverResponseToRide struct {
	RideID                  string            `json:"ride_id"`
	DriverID                string            `json:"driver_id"`
	Accepted                bool              `json:"accepted"`
	EstimatedArrivalMinutes float64           `json:"estimated_arrival_minutes"`
	DriverLocation          Location          `json:"driver_location"`
	DriverInfo              DriverInformation `json:"driver_info"`
	CorrelationID           string            `json:"correlation_id"`
}

type DriverInformation struct {
	Rating       float64 `json:"rating"`
	VehicleAttrs Vehicle `json:"vehicle"`
}

type DriverStatusToRide struct {
	DriverID  string    `json:"driver_id"`
	Status    string    `json:"status"`
	RideID    string    `json:"ride_id"`
	Timestamp time.Time `json:"timestamp"`
}
