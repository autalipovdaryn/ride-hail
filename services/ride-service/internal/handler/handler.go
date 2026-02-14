package handler

import "net/http"

type Handler struct {
	Addr string
	// srv Service
}

func New(addr string) *Handler {
	return &Handler{
		Addr: addr,
	}
}

func (h *Handler) Router() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("/rides", h.CreateRide)
	mux.HandleFunc("/rides/{ride_id}/cancel", h.CancelRide)
	return mux
}

// Ride Service 	POST 	/rides 	Create a new ride request
// Ride Service 	POST 	/rides/{ride_id}/cancel 	Cancel a ride
