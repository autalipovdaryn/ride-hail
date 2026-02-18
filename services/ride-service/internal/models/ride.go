package models

import "math"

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
