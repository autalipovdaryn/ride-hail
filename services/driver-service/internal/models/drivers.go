package models

import "fmt"

type Drivers struct {
	ID            string
	LicenseNumber string
	Rate          vehicleType
	VehicleAttrs  []byte
	Rating        float32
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

type Vehicle struct {
	VehicleMake  string
	VehicleModel string
	VehicleColor string
	VehiclePlate string
	VehicleYear  int
}

type driverStatus string

const (
	DriverStatusAVAILABLE driverStatus = "AVAILABLE"
	DriverStatusOFFLINE   driverStatus = "OFFLINE"
	DriverStatusBUSY      driverStatus = "BUSY"
	DriverStatusEN_ROUTE  driverStatus = "EN_ROUTE"
)

type vehicleType string

const (
	VehicleTypeECONOMY vehicleType = "ECONOMY"
	VehicleTypePREMIUM vehicleType = "PREMIUM"
	VehicleTypeXL      vehicleType = "XL"
)
