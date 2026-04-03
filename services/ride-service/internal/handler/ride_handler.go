package handler

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	errs "ride-service/internal/errors"
	"ride-service/internal/models"
)

func (h *Handler) CreateRide(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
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

	if err := ValidateCoordinates(req.PickupLatitude, req.PickupLongitude); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if err := ValidateCoordinates(req.DestinationLatitude, req.DestinationLongitude); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// if req.PickupLatitude < -90 || req.PickupLatitude > 90 {
	// 	w.WriteHeader(http.StatusBadRequest)
	// 	http.Error(w, "latitude must be between -90 and 90", http.StatusBadRequest)
	// 	return
	// }

	// if req.PickupLongitude < -180 || req.PickupLongitude > 180 {
	// 	w.WriteHeader(http.StatusBadRequest)
	// 	http.Error(w, "longitude must be between -180 and 180", http.StatusBadRequest)
	// 	return
	// }

	// // опционально — защита от мусора
	// if req.PickupLatitude == 0 && req.PickupLongitude == 0 {
	// 	w.WriteHeader(http.StatusBadRequest)
	// 	http.Error(w, "coordinates cannot be (0,0)", http.StatusBadRequest)
	// 	return
	// }

	// if req.DestinationLatitude < -90 || req.DestinationLatitude > 90 {
	// 	w.WriteHeader(http.StatusBadRequest)
	// 	http.Error(w, "latitude must be between -90 and 90", http.StatusBadRequest)
	// 	return
	// }

	// if req.DestinationLongitude < -180 || req.DestinationLongitude > 180 {
	// 	w.WriteHeader(http.StatusBadRequest)
	// 	http.Error(w, "longitude must be between -180 and 180", http.StatusBadRequest)
	// 	return
	// }

	// // опционально — защита от мусора
	// if req.DestinationLatitude == 0 && req.DestinationLongitude == 0 {
	// 	w.WriteHeader(http.StatusBadRequest)
	// 	http.Error(w, "coordinates cannot be (0,0)", http.StatusBadRequest)
	// 	return
	// }

	reqId := getContextStringValueWithDefault(r.Context(), contextKeyReqId)

	ride, err := h.rideService.CreateRide(r.Context(), req, reqId)
	if err != nil {
		if errors.Is(err, errs.ErrNotFound) {
			h.log.Error("user not found", slog.Any("error", err))
			w.WriteHeader(http.StatusNotFound)
			http.NotFound(w, r)
			return
		}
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

	if req.Reason == "" {
		w.WriteHeader(http.StatusBadRequest)
		http.Error(w, "specify the reason", http.StatusBadRequest)
		return
	}

	// TODO: call service: resp := service(req)
	if err := h.rideService.CancelRide(r.Context(), rideId, req.Reason); err != nil {
		h.log.Error("cancel ride error", slog.Any("error", err))
		if errors.Is(err, errs.ErrNotFound) {
			w.WriteHeader(http.StatusNotFound)
			http.Error(w, "not found", http.StatusNotFound)
			return
		}
		if errors.Is(err, errs.ErrCanNotCancelRide) {
			w.WriteHeader(http.StatusBadRequest)
			http.Error(w, "driver already matched, you can not cancel the ride", http.StatusBadRequest)
			return
		}
	}

	var resp = struct {
		RideID      string    `json:"ride_id"`
		Status      string    `json:"status"`
		CancelledAt time.Time `json:"cancelled_at"`
		Message     string    `json:"message"`
	}{
		RideID:      rideId,
		Status:      string(models.RideStatusCANCELLED),
		CancelledAt: time.Now(),
		Message:     "Ride cancelled successfully",
	}

	if err := json.NewEncoder(w).Encode(resp); err != nil {
		h.log.Error("cancel ride response error", slog.Any("error", err))
		return
	}
}

func getContextStringValueWithDefault(ctx context.Context, key string) string {
	if v := ctx.Value(key); v != nil {
		if value, ok := v.(string); ok {
			return value
		}
	}
	return ""
}

func ValidateCoordinates(lat, lng float64) error {
	if lat < -90 || lat > 90 {
		return fmt.Errorf("latitude must be between -90 and 90")
	}

	if lng < -180 || lng > 180 {
		return fmt.Errorf("longitude must be between -180 and 180")
	}

	// опционально — защита от мусора
	if lat == 0 && lng == 0 {
		return fmt.Errorf("coordinates cannot be (0,0)")
	}

	return nil
}
