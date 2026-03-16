package models

type RideEvent struct {
	ID        string
	RideID    string
	Type      eventType
	EventData []byte
}

// type eventData struct {
// 	OldStatus          string        `json:"old_status,omitempty"`
// 	NewStatus          string        `json:"new_status,omitempty"`
// 	DriverID           string        `json:"driver_id,omitempty"`
// 	PickupAddress      eventLocation `json:"pickup_location,omitempty"`
// 	DestinationAddress eventLocation `json:"destination_location,omitempty"`
// 	EstimatedArrival   time.Time     `json:"estimated_arrival,omitempty"`
// }

// type eventLocation struct {
// 	Latitude  float64 `json:"lat,omitempty"`
// 	Longitude float64 `json:"lon,omitempty"`
// }

type eventType string

const (
	EventTypeRIDE_REQUESTED   = "RIDE_REQUESTED"
	EventTypeDRIVER_MATCHED   = "DRIVER_MATCHED"
	EventTypeDRIVER_ARRIVED   = "DRIVER_ARRIVED"
	EventTypeRIDE_STARTED     = "RIDE_STARTED"
	EventTypeRIDE_COMPLETED   = "RIDE_COMPLETED"
	EventTypeRIDE_CANCELLED   = "RIDE_CANCELLED"
	EventTypeSTATUS_CHANGED   = "STATUS_CHANGED"
	EventTypeLOCATION_UPDATED = "LOCATION_UPDATED"
	EventTypeFARE_ADJUSTED    = "FARE_ADJUSTED"
)
