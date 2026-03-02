package handler

import (
	"context"
	"log/slog"
	"net/http"
)

type UserService interface {
	RegisterUser(ctx context.Context, email, role, password string) (string, string, error)
	LoginUser(ctx context.Context, email, password string) (string, string, error)
}

type Handler struct {
	Addr        string
	userService UserService
	log         *slog.Logger
}

func New(addr string, userService UserService, log *slog.Logger) *Handler {
	return &Handler{
		Addr:        addr,
		userService: userService,
		log:         log,
	}
}

func (h *Handler) Router() *http.ServeMux {
	mux := http.NewServeMux()
	// ride
	mux.HandleFunc("/rides", h.CreateRide)
	mux.HandleFunc("/rides/{ride_id}/cancel", h.CancelRide)
	// auth
	mux.HandleFunc("/rides/users/rigister", h.Register)

	return mux
}

// Ride Service 	POST 	/rides 	Create a new ride request
// Ride Service 	POST 	/rides/{ride_id}/cancel 	Cancel a ride
//   							POST /auth/register

// 								POST /rides/auth/login
