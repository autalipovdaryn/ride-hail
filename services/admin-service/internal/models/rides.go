package models

import "time"

type ActiveRidesResponse struct {
	Rides      []ActiveRide `json:"rides"`
	TotalCount int          `json:"total_count"`
	Page       int          `json:"page"`
	PageSize   int          `json:"page_size"`
}

type ActiveRide struct {
	RideID                string         `json:"ride_id"`
	RideNumber            string         `json:"ride_number"`
	Status                string         `json:"status"`
	PassengerID           string         `json:"passenger_id"`
	DriverID              string         `json:"driver_id"`
	PickupAddress         string         `json:"pickup_address"`
	DestinationAddress    string         `json:"destination_address"`
	StartedAt             *time.Time     `json:"started_at"`
	EstimatedCompletion   *time.Time     `json:"estimated_completion"`
	CurrentDriverLocation DriverLocation `json:"current_driver_location"`
	DistanceCompletedKM   float64        `json:"distance_completed_km"`
	DistanceRemainingKM   float64        `json:"distance_remaining_km"`
}

type DriverLocation struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}
