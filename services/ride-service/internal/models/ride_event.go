package models

type RideEvent struct {
	ID        string
	RideID    string
	Type      eventType
	eventData []byte
}

type eventType string

const (
	eventTypeRIDE_REQUESTED   = "RIDE_REQUESTED"
	eventTypeDRIVER_MATCHED   = "DRIVER_MATCHED"
	eventTypeDRIVER_ARRIVED   = "DRIVER_ARRIVED"
	eventTypeRIDE_STARTED     = "RIDE_STARTED"
	eventTypeRIDE_COMPLETED   = "RIDE_COMPLETED"
	eventTypeRIDE_CANCELLED   = "RIDE_CANCELLED"
	eventTypeSTATUS_CHANGED   = "STATUS_CHANGED"
	eventTypeLOCATION_UPDATED = "LOCATION_UPDATED"
	eventTypeFARE_ADJUSTED    = "FARE_ADJUSTED"
)
