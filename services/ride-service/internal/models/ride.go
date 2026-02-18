package models

type Ride struct {
	ID                      string
	RideNumber              string
	PassengerID             string
	DriverID                string
	Type                    vehicleType
	Status                  rideStatus
	Priority                int
	FinalFare               int64
	PickupCoordinateID      string
	DestinationCoordinateID string
}

type vehicleType string

const (
	VehicleTypeECONOMY       vehicleType = "ECONOMY"
	VehicleTypePREMIUM       vehicleType = "PREMIUM"
	VehicleTypeXLvehicleType             = "XL"
)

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
