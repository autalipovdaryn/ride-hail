package handler

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"time"
)

func (h *Handler) CreateRide(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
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
		http.Error(w, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
		return
	}

	ride, err := h.rideService.CreateRide(r.Context(), req)
	if err != nil {
		h.log.Error("Create ride error", slog.Any("error", err))
		w.WriteHeader(http.StatusInternalServerError)
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	var resp struct {
		RideID                   string  `json:"ride_id"`
		RideNumber               string  `json:"ride_number"`
		Status                   string  `json:"status"`
		EstimatedFare            float64 `json:"estimated_fare"`
		EstimatedDurationMinutes float64 `json:"estimated_duration_minutes"`
		EstimatedDistanceKm      float64 `json:"estimated_distance_km"`
	}

	resp.RideID = ride.ID
	resp.RideNumber = ride.RideNumber
	resp.Status = string(ride.Status)
	resp.EstimatedFare = float64(ride.EstimatedFare) / 100.0
	resp.EstimatedDurationMinutes = ride.DurationMinutes
	resp.EstimatedDistanceKm = ride.DistanceKM

	w.Header().Set("Content-Type", "application/json")

	w.WriteHeader(http.StatusOK)
	if err = json.NewEncoder(w).Encode(resp); err != nil {
		h.log.Error("Encode message error", slog.Any("error", err))
		w.WriteHeader(http.StatusInternalServerError)
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}
	h.log.Info("order requested")
}

func (h *Handler) CancelRide(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	rideId := r.PathValue("ride_id")
	if rideId == "" {
		w.WriteHeader(http.StatusBadRequest)
		http.Error(w, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
		return
	}

	var req struct {
		Reason string `json:"reason"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		http.Error(w, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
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
