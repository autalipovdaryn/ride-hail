package handler

import "net/http"

type Handler struct {
	// srv Service
}

func New() *Handler {
	return &Handler{}
}

func (h *Handler) Router() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("/rides", h.CreateRide)
	return mux
}

// Ride Service 	POST 	/rides 	Create a new ride request
// Ride Service 	POST 	/rides/{ride_id}/cancel 	Cancel a ride
