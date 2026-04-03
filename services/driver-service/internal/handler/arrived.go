package handler

import (
	"context"
	errs "driver-service/internal/errors"
	"driver-service/internal/models"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"time"
)

type rideService interface {
	DriverArrived(ctx context.Context, driverID, rideID string) error
	StartRide(ctx context.Context, driverID, rideID string) error
	CompleteRide(ctx context.Context, driverID, rideID string, distanceKM, durationMin float64) (float64, error)
}

func (h *Handler) CompleteRide(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
		return
	}

	driverId := r.PathValue("driver_id")
	if driverId == "" {
		http.Error(w, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
		return
	}

	var req struct {
		RideID   string `json:"ride_id"`
		Location struct {
			Latitude  float64 `json:"latitude"`
			Longitude float64 `json:"longitude"`
		} `json:"final_location"`
		ActualDistanceKM      float64 `json:"actual_distance_km"`
		ActualDurationMinutes float64 `json:"actual_duration_minutes"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "invalid request body"})
		return
	}

	if err := ValidateCoordinates(req.Location.Latitude, req.Location.Longitude); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if req.ActualDistanceKM < 0 {
		http.Error(w, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
		return
	}

	if req.ActualDurationMinutes < 0 {
		http.Error(w, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
		return
	}

	reqId := getContextStringValueWithDefault(r.Context(), contextKeyReqId)
	driverEarnings, err := h.rideSrv.CompleteRide(r.Context(), driverId, req.RideID, req.ActualDistanceKM, req.ActualDurationMinutes)
	if err != nil {
		h.log.Error("complete ride error", slog.String("request_id", reqId), slog.String("driver_id", driverId), slog.Any("error", err))
		if errors.Is(err, errs.ErrNotFound) {
			http.Error(w, "driver or ride is not found", http.StatusNotFound)
			return
		}
		if errors.Is(err, errs.ErrInvalidDriverStatus) {
			http.Error(w, "you are not in progress", http.StatusBadRequest)
			return
		}
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	var resp = struct {
		RideID         string    `json:"ride_id"`
		Status         string    `json:"status"`
		CompletedAt    time.Time `json:"completed_at"`
		DriverEarnings float64   `json:"driver_earnings"`
		Message        string    `json:"message"`
	}{
		RideID:         req.RideID,
		Status:         string(models.DriverStatusAVAILABLE),
		CompletedAt:    time.Now(),
		DriverEarnings: driverEarnings,
		Message:        "Ride completed successfully",
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		h.log.Error("encode error", slog.String("request_id", reqId))
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

}

func (h *Handler) StartRide(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
		return
	}

	driverId := r.PathValue("driver_id")
	if driverId == "" {
		http.Error(w, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
		return
	}

	var req struct {
		RideID   string `json:"ride_id"`
		Location struct {
			Latitude  float64 `json:"latitude"`
			Longitude float64 `json:"longitude"`
		} `json:"driver_location"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "invalid request body"})
		return
	}

	if err := ValidateCoordinates(req.Location.Latitude, req.Location.Longitude); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	reqId := getContextStringValueWithDefault(r.Context(), contextKeyReqId)
	if err := h.rideSrv.StartRide(r.Context(), driverId, req.RideID); err != nil {
		h.log.Error("start ride error", slog.String("request_id", reqId), slog.String("driver_id", driverId), slog.Any("error", err))
		if errors.Is(err, errs.ErrNotFound) {
			http.Error(w, "driver is not found", http.StatusNotFound)
			return
		}
		if errors.Is(err, errs.ErrInvalidDriverStatus) {
			http.Error(w, "you are not arrived", http.StatusBadRequest)
			return
		}
		h.log.Error("start ride error", slog.String("request_id", reqId), slog.String("driver_id", driverId), slog.Any("error", err))
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	var resp = struct {
		RideID    string    `json:"ride_id"`
		Status    string    `json:"status"`
		StartedAt time.Time `json:"started_at"`
		Message   string    `json:"message"`
	}{
		RideID:    req.RideID,
		Status:    string(models.DriverStatusBUSY),
		StartedAt: time.Now(),
		Message:   "Ride started successfully",
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		h.log.Error("encode error", slog.String("request_id", reqId))
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}
}

func (h *Handler) Arrived(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
		return
	}

	driverId := r.PathValue("driver_id")
	if driverId == "" {
		http.Error(w, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
		return
	}

	var req struct {
		RideID   string `json:"ride_id"`
		Location struct {
			Latitude  float64 `json:"latitude"`
			Longitude float64 `json:"longitude"`
		} `json:"driver_location"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "invalid request body"})
		return
	}

	if err := ValidateCoordinates(req.Location.Latitude, req.Location.Longitude); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	reqId := getContextStringValueWithDefault(r.Context(), contextKeyReqId)
	if err := h.rideSrv.DriverArrived(r.Context(), driverId, req.RideID); err != nil {
		h.log.Error("driver arrived error", slog.String("request_id", reqId), slog.String("driver_id", driverId), slog.Any("error", err))
		if errors.Is(err, errs.ErrNotFound) {
			http.Error(w, "driver is not found", http.StatusNotFound)
			return
		}
		if errors.Is(err, errs.ErrInvalidDriverStatus) {
			http.Error(w, "you are not en route", http.StatusBadRequest)
			return
		}
		h.log.Error("driver arrived error", slog.String("request_id", reqId), slog.String("driver_id", driverId), slog.Any("error", err))
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	var resp = struct {
		RideID    string    `json:"ride_id"`
		Status    string    `json:"status"`
		StartedAt time.Time `json:"started_at"`
		Message   string    `json:"message"`
	}{
		RideID:    req.RideID,
		Status:    string(models.DriverStatusARRIVED),
		StartedAt: time.Now(),
		Message:   "You are on pickup location",
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		h.log.Error("encode error", slog.String("request_id", reqId))
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}
}
