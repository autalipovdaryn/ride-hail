package handler

import (
	"encoding/json"
	"net/http"
	"time"
)

func (h *Handler) CreateRide(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		json.NewEncoder(w).Encode(map[string]string{"error": http.StatusText(http.StatusMethodNotAllowed)})
		return
	}

	var req struct {
		PassengerID          string  `json:"passenger_id"`
		PickupLatitude       float64 `json:"pickup_latitude"`
		PickupLongitude      float64 `json:"pickup_longitude"`
		PickupAddress        string  `json:"pickup_address"`
		DestinationLatitude  float64 `json:"destination_latitude"`
		DestinationLongitude float64 `json:"destination_longitude"`
		DestinationAddress   string  `json:"destination_address"`
		RideType             string  `json:"ride_type"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": http.StatusText(http.StatusBadRequest)})
		return
	}

	// TODO: call service: resp := service(req)

	var resp struct {
		RideID                   string  `json:"ride_id"`
		RideNumber               string  `json:"ride_number"`
		Status                   string  `json:"status"`
		EstimatedFare            float64 `json:"estimated_fare"`
		EstimatedDurationMinutes int     `json:"estimated_duration_minutes"`
		EstimatedDistanceKm      float64 `json:"estimated_distance_km"`
	}

	w.Header().Set("Content-Type", "application/json")

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(resp)
}

func (h *Handler) CancelRide(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		json.NewEncoder(w).Encode(map[string]string{"error": http.StatusText(http.StatusMethodNotAllowed)})
		return
	}

	rideId := r.PathValue("ride_id")
	if rideId == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": http.StatusText(http.StatusBadRequest)})
		return
	}

	var req struct {
		Reason string `json:"reason"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": http.StatusText(http.StatusBadRequest)})
		return
	}

	// TODO: call service: resp := service(req)

	var resp struct {
		RideID      string    `json:"ride_id"`
		Status      string    `json:"status"`
		CancelledAt time.Time `json:"cancelled_at"`
		Message     string    `json:"message"`
	}

	json.NewEncoder(w).Encode(resp)
}
