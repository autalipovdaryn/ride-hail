package models

import "time"

type LocationUpdate struct {
	DriverID       string    `json:"driver_id"`
	RideID         string    `json:"ride_id"`
	Location       Location  `json:"location"`
	SpeedKMH       float64   `json:"speed_kmh"`
	HeadingDegrees float64   `json:"heading_degrees"`
	Timestamp      time.Time `json:"timestamp"`
}
