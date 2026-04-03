package models

import "time"

type LocationFanoutMsg struct {
	DriverID       string    `json:"driver_id"`
	RideID         string    `json:"ride_id"`
	Location       Location  `json:"location"`
	SpeedKMH       float64   `json:"speed_kmh"`
	HeadingDegrees float64   `json:"heading_degrees"`
	Timestamp      time.Time `json:"timestamp"`
}

// {
//   "driver_id": "660e8400-e29b-41d4-a716-446655440001",
//   "ride_id": "550e8400-e29b-41d4-a716-446655440000",
//   "location": {
//     "lat": 43.236,
//     "lng": 76.886
//   },
//   "speed_kmh": 45.0,
//   "heading_degrees": 180.0,
//   "timestamp": "2024-12-16T10:35:30Z"
// }
