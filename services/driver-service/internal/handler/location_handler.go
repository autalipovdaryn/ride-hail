package handler

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"time"

	errs "driver-service/internal/errors"
)

type locationHistory interface {
	UpdateDriverLocationApi(ctx context.Context, driverId string, lat, lon, acc, speed, headingDegrees float64) (string, error)
	UpdateDriverLocationWS(ctx context.Context, driverId, rideId string, lat, lon, acc, speed, headingDegrees float64) (string, error)
}

func (h *Handler) UpdateLocation(w http.ResponseWriter, r *http.Request) {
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
		Latitude       float64 `json:"latitude"`
		Longitude      float64 `json:"longitude"`
		AccuracyMeters float64 `json:"accuracy_meters"`
		SpeedKMH       float64 `json:"speed_kmh"`
		HeadingDegrees float64 `json:"heading_degrees"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "invalid request body"})
		return
	}

	if err := ValidateCoordinates(req.Latitude, req.Longitude); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if err := ValidateLocationExtras(
		req.AccuracyMeters,
		req.SpeedKMH,
		req.HeadingDegrees,
	); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	reqId := getContextStringValueWithDefault(r.Context(), contextKeyReqId)
	coordinateId, err := h.locationHistoryService.UpdateDriverLocationApi(r.Context(), driverId, req.Latitude, req.Longitude, req.AccuracyMeters, req.SpeedKMH, req.HeadingDegrees)
	if err != nil {
		if errors.Is(err, errs.ErrInvalidRequest) {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(map[string]string{"error": "invalid request, you need to be online or you has invalid id"})
			return
		}
		h.log.Error("update driver location error", slog.String("req_id", reqId), slog.Any("error", err))
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	var resp struct {
		CoordinateID string    `json:"coordinate_id"`
		UpdatedAt    time.Time `json:"updated_at"`
	}

	resp.CoordinateID = coordinateId
	resp.UpdatedAt = time.Now()

	if err = json.NewEncoder(w).Encode(resp); err != nil {
		h.log.Error("update driver location error", slog.String("req_id", reqId), slog.Any("error", err))
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}
}
