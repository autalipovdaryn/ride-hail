package models

type MsgFromDriver struct {
	Type            string   `json:"type"`
	RideID          string   `json:"ride_id"`
	Accepted        bool     `json:"accepted"`
	CurrentLocation Location `json:"current_location"`
	CorrelationID   string   `json:"correlation_id"`
}

type MsgFromDriverLocationUpdate struct {
	Type           string  `json:"type"`
	RideID         string  `json:"ride_id"`
	Lat            float64 `json:"latitude"`
	Lon            float64 `json:"longitude"`
	AccuracyMeters float64 `json:"accuracy_meters"`
	SpeedKMH       float64 `json:"speed_kmh"`
	HeadingDegrees float64 `json:"heading_degrees"`
}

// {
//   "type": "location_update",
//   "latitude": 43.236,
//   "longitude": 76.886,
//   "accuracy_meters": 5.0,
//   "speed_kmh": 45.0,
//   "heading_degrees": 180.0
// }
