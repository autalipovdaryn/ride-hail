package models

import "time"

type MatchNotification struct {
	Type          string            `json:"type"`
	RideID        string            `json:"ride_id"`
	DriverID      string            `json:"driver_id"`
	RideNumber    string            `json:"ride_number"`
	Status        string            `json:"status"`
	DriverInfo    DriverInformation `json:"driver_info"`
	CorrelationID string            `json:"correlation_id"`
}

type StatusUpdateNotification struct {
	Type    string `json:"type"`
	RideID  string `json:"ride_id"`
	Status  string `json:"status"`
	Message string `json:"message"`
}

type LocationUpdateMsgToPassenger struct {
	Type       string `json:"type"`
	RideID     string `json:"ride_id"`
	RideNumber string `json:"ride_number"`

	DriverLocation Location `json:"driver_location"`

	EstimatedArrival   time.Time `json:"estimated_arrival"`
	DistanceToPickupKM float64   `json:"distance_to_pickup_km"`
}

// To Passenger - Location Update:

// {
//   "type": "driver_location_update",
//   "ride_id": "550e8400-e29b-41d4-a716-446655440000",
//   "driver_location": {
//     "lat": 43.236,
//     "lng": 76.886
//   },
//   "estimated_arrival": "2024-12-16T10:34:00Z",
//   "distance_to_pickup_km": 1.2
// }
