package models

import "time"

type RideStatus struct {
	RideID        string    `json:"ride_id"`
	Status        string    `json:"status"`
	Timestamp     time.Time `json:"timestamp"`
	DriverID      string    `json:"driver_id"`
	CorrelationID string    `json:"correlation_id"`
}

type MsgToDriverRideDetails struct {
	Type           string   `json:"type"`
	RideID         string   `json:"ride_id"`
	PickupLocation Location `json:"pickup_location"`
}
