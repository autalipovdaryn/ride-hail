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
	CheckToken(tokenStr string) (string, models.UserRole, error)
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
	}, reqId string) (models.Ride, error)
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

	mux.Handle("/rides/users/rigister", h.Recovery(h.LogRequest(http.HandlerFunc(h.Register))))
	mux.Handle("/rides/users/login", h.Recovery(h.LogRequest(http.HandlerFunc(h.Login))))

	// ride

	mux.Handle("POST /rides", h.Recovery(h.LogRequest(h.CheckToken(http.HandlerFunc(h.CreateRide)))))
	mux.Handle("/rides/{ride_id}/cancel", h.Recovery(h.LogRequest(h.CheckToken(http.HandlerFunc(h.CancelRide)))))

	return mux
}

// Ride Service 	POST 	/rides 	Create a new ride request
// Ride Service 	POST 	/rides/{ride_id}/cancel 	Cancel a ride
//   							POST /auth/register

// 								POST /rides/auth/login
