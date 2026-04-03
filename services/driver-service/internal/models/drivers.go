package models

import "fmt"

type Drivers struct {
	ID            string
	LicenseNumber string
	VehicleType   vehicleType
	VehicleAttrs  Vehicle
	Rating        float64
	TotalRides    int
	TotalEarnings int64
	Status        driverStatus
	IsVerified    bool
}

type NearbyDriver struct {
	ID         string
	Email      string
	Rating     float64
	Latitude   float64
	Longitude  float64
	DistanceKm float64
}

func ParseVehicleType(t string) (vehicleType, error) {
	switch t {
	case string(VehicleTypeECONOMY):
		return VehicleTypeECONOMY, nil
	case string(VehicleTypePREMIUM):
		return VehicleTypePREMIUM, nil
	case string(VehicleTypeXL):
		return VehicleTypeXL, nil
	default:
		return "", fmt.Errorf("invalid vehicle type: %v", t)
	}
}

func ParseDriverStatus(s string) (driverStatus, error) {
	switch s {
	case string(DriverStatusAVAILABLE):
		return DriverStatusAVAILABLE, nil
	case string(DriverStatusOFFLINE):
		return DriverStatusOFFLINE, nil
	case string(DriverStatusBUSY):
		return DriverStatusBUSY, nil
	case string(DriverStatusEN_ROUTE):
		return DriverStatusEN_ROUTE, nil
	default:
		return "", fmt.Errorf("invalid driver status: %v", s)
	}
}

type Vehicle struct {
	VehicleMake  string `json:"vehicle_make"`
	VehicleModel string `json:"vehicle_model"`
	VehicleColor string `json:"vehicle_color"`
	VehiclePlate string `json:"vehicle_plate"`
	VehicleYear  int    `json:"vehicle_year"`
}

type driverStatus string

const (
	DriverStatusAVAILABLE driverStatus = "AVAILABLE"
	DriverStatusOFFLINE   driverStatus = "OFFLINE"
	DriverStatusBUSY      driverStatus = "BUSY"
	DriverStatusEN_ROUTE  driverStatus = "EN_ROUTE"
	DriverStatusARRIVED   driverStatus = "ARRIVED"
)

type vehicleType string

const (
	VehicleTypeECONOMY vehicleType = "ECONOMY"
	VehicleTypePREMIUM vehicleType = "PREMIUM"
	VehicleTypeXL      vehicleType = "XL"
)
