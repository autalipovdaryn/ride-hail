package models

import "time"

type Session struct {
	ID            string
	DriverId      string
	StartedAt     time.Time
	EndedAt       time.Time
	TotalRides    int
	TotalEarnings int64
	DurationHours float64
}
