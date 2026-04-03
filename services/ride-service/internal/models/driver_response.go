package models

type DriverResponse struct {
	RideID                  string            `json:"ride_id"`
	DriverID                string            `json:"driver_id"`
	Accepted                bool              `json:"accepted"`
	EstimatedArrivalMinutes float64           `json:"estimated_arrival_minutes"`
	DriverLocation          Location          `json:"driver_location"`
	DriverInfo              DriverInformation `json:"driver_info"`
	CorrelationID           string            `json:"correlation_id"`
}

type DriverInformation struct {
	Rating       float64 `json:"rating"`
	VehicleAttrs Vehicle `json:"vehicle"`
}

type Location struct {
	Lat     float64 `json:"lat"`
	Lon     float64 `json:"lng"`
	Address string  `json:"address,omitempty"`
}

type Vehicle struct {
	VehicleMake  string `json:"vehicle_make"`
	VehicleModel string `json:"vehicle_model"`
	VehicleColor string `json:"vehicle_color"`
	VehiclePlate string `json:"vehicle_plate"`
	VehicleYear  int    `json:"vehicle_year,omitempty"`
}
