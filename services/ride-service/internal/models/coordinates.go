package models

type Coordinates struct {
	ID string

	EntityID   string
	EntityType entityType

	Address   string
	Latitude  float64
	Longitude float64

	IsCurrent bool
}

type entityType string

const (
	EntityTypeDriver    = "driver"
	EntityTypePassenger = "passenger"
)
