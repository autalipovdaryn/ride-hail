package models

import "math"

type Coordinates struct {
	ID              string
	EntityID        string
	EntityType      entityType
	Address         string
	Latitude        float64
	Longitude       float64
	Fare            int64
	DistanceKM      float64
	DurationMinutes int
	IsCurrent       bool
}

type entityType string

const (
	EntityTypeDriver    = "driver"
	EntityTypePassenger = "passenger"
)

const EarthRadiusKm = 6371

func toRadians(deg float64) float64 {
	return deg * math.Pi / 180
}

func Haversine(lat1, lon1, lat2, lon2 float64) float64 {
	// Перевод в радианы
	lat1Rad := toRadians(lat1)
	lon1Rad := toRadians(lon1)
	lat2Rad := toRadians(lat2)
	lon2Rad := toRadians(lon2)

	// Разницы
	dLat := lat2Rad - lat1Rad
	dLon := lon2Rad - lon1Rad

	// Формула Haversine
	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(lat1Rad)*math.Cos(lat2Rad)*
			math.Sin(dLon/2)*math.Sin(dLon/2)

	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))

	return EarthRadiusKm * c
}
