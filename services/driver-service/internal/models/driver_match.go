package models

import "time"

type MsgDriverMatch struct {
	RideID           string   `json:"ride_id"`
	RideNumber       string   `json:"ride_number"`
	PickupLocation   Location `json:"pickup_location"`
	DistanceLocation Location `json:"destination_location"`
	RideType         string   `json:"ride_type"`
	EstimatedFare    float64  `json:"estimated_fare"`
	DistanceKM       float64  `json:"max_distance_km"`
	TimeoutSeconds   int8     `json:"timeout_seconds"`
	CorrelationId    string   `json:"correlation_id"`
}

type Location struct {
	Lat     float64 `json:"lat"`
	Lon     float64 `json:"lng"`
	Address string  `json:"address,omitempty"`
}

type BaseMessage struct {
	Type string `json:"type"`
}

type MsgToDriver struct {
	Type             string   `json:"type"`
	RideID           string   `json:"ride_id"`
	RideNumber       string   `json:"ride_number"`
	PickupLocation   Location `json:"pickup_location"`
	DistanceLocation Location `json:"destination_location"`

	EstimatedFare  float64 `json:"estimated_fare"`
	DriverEarnings float64 `json:"driver_earnings"`

	ExpiresAt time.Time `json:"expires_at"`

	CorrelationID string `json:"correlation_id"`
}
