package models

import "time"

type MsgRideTopic struct {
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

type MsgRideTopicStatusUpdate struct {
	RideID        string    `json:"ride_id"`
	Status        string    `json:"status"`
	Timestamp     time.Time `json:"timestamp"`
	DriverID      string    `json:"driver_id"`
	CorrelationID string    `json:"correlation_id"`
}

// 	Status Update → ride_topic exchange → ride.status.{status}

// {
//   "ride_id": "550e8400-e29b-41d4-a716-446655440000",
//   "status": "IN_PROGRESS",
//   "timestamp": "2024-12-16T10:35:00Z",
//   "driver_id": "660e8400-e29b-41d4-a716-446655440001",
//   "correlation_id": "req_123456"
// }
