package models

import "fmt"

type Ride struct {
	ID         string
	RideNumber string

	PassengerID string
	DriverID    string

	Type     vehicleType
	Status   rideStatus
	Priority int

	EstimatedFare   int64
	FinalFare       int64
	DistanceKM      float64
	DurationMinutes float64

	PickupCoordinateID      string
	DestinationCoordinateID string
}

type vehicleType string

const (
	VehicleTypeECONOMY vehicleType = "ECONOMY"
	VehicleTypePREMIUM vehicleType = "PREMIUM"
	VehicleTypeXL      vehicleType = "XL"
)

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

type rideStatus string

const (
	RideStatusREQUESTED   rideStatus = "REQUESTED"   // Поездка запрошена пассажиром
	RideStatusMATCHED     rideStatus = "MATCHED"     // Водитель назначен на поездку
	RideStatusEN_ROUTE    rideStatus = "EN_ROUTE"    // Водитель едет к месту посадки
	RideStatusARRIVED     rideStatus = "ARRIVED"     // Водитель прибыл к месту посадки
	RideStatusIN_PROGRESS rideStatus = "IN_PROGRESS" // Поездка выполняется
	RideStatusCOMPLETED   rideStatus = "COMPLETED"   // Поездка успешно завершена
	RideStatusCANCELLED   rideStatus = "CANCELLED"   // Поездка отменена
)
