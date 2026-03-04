package handler

import (
	"context"
	"log/slog"
	"net/http"
	"ride-service/internal/models"
)

type UserService interface {
	RegisterUser(ctx context.Context, email, role, password string) (string, string, error)
	LoginUser(ctx context.Context, email, password string) (string, string, error)
}

type RideService interface {
	CreateRide(ctx context.Context, req struct {
		PassengerID          string  `json:"passenger_id"`
		PickupLatitude       float64 `json:"pickup_latitude"`
		PickupLongitude      float64 `json:"pickup_longitude"`
		PickupAddress        string  `json:"pickup_address"`
		DestinationLatitude  float64 `json:"destination_latitude"`
		DestinationLongitude float64 `json:"destination_longitude"`
		DestinationAddress   string  `json:"destination_address"`
		RideType             string  `json:"ride_type"`
	}) (models.Ride, error)
}

type Handler struct {
	Addr        string
	userService UserService
	log         *slog.Logger
	rideService RideService
}

func New(addr string, userService UserService, rideService RideService, log *slog.Logger) *Handler {
	return &Handler{
		Addr:        addr,
		userService: userService,
		log:         log,
		rideService: rideService,
	}
}

func (h *Handler) Router() *http.ServeMux {
	mux := http.NewServeMux()
	// auth
	mux.HandleFunc("/rides/users/rigister", h.Register)
	mux.HandleFunc("/rides/users/login", h.Login)

	// ride
	mux.HandleFunc("/rides", h.CreateRide)
	mux.HandleFunc("/rides/{ride_id}/cancel", h.CancelRide)

	return mux
}

// Ride Service 	POST 	/rides 	Create a new ride request
// Ride Service 	POST 	/rides/{ride_id}/cancel 	Cancel a ride
//   							POST /auth/register

// 								POST /rides/auth/login
