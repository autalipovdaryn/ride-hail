package models

import "time"

type LocationHistory struct {
	ID string

	CoordinateID string
	DriverID     string

	Latitude       float64
	Longitude      float64
	AccuracyMeters float64
	SpeedKMH       float64
	HeadingDegrees float64
	RecordedAt     time.Time
	RideID         *string
}
