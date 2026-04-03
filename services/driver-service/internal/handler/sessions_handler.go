package handler

import (
	"context"
	errs "driver-service/internal/errors"
	"driver-service/internal/models"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
)

type driverSessionService interface {
	CheckDriverStatus(ctx context.Context, driverID string) (string, error)
	Online(ctx context.Context, driverId string, lat, lon float64) (string, error)
	Offline(ctx context.Context, driverId string) (models.Session, error)
}

func (h *Handler) DriverOffline(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
		return
	}

	driverId := r.PathValue("driver_id")
	if driverId == "" {
		http.Error(w, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
		return
	}

	reqId := getContextStringValueWithDefault(r.Context(), contextKeyReqId)
	session, err := h.sessionService.Offline(r.Context(), driverId)
	if err != nil {
		if errors.Is(err, errs.ErrNotFound) {
			http.Error(w, "you are not registered", http.StatusNotFound)
			return
		}
		if errors.Is(err, errs.ErrInvalidDriverStatus) {
			http.Error(w, "you are already offline", http.StatusBadRequest)
			return
		}
		h.log.Error("start driver session error", slog.String("request_id", reqId), slog.Any("error", err))
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	var resp struct {
		Status         string `json:"status"`
		SessionId      string `json:"session_id"`
		SessionSummary struct {
			DurationHours  float64 `json:"duration_hours"`
			RidesCompleted int     `json:"rides_completed"`
			Earnings       float64 `json:"earnings"`
		} `json:"session_summary"`
		Msg string `json:"message"`
	}

	resp.Status = string(models.DriverStatusOFFLINE)
	resp.SessionId = session.ID
	resp.SessionSummary = struct {
		DurationHours  float64 `json:"duration_hours"`
		RidesCompleted int     `json:"rides_completed"`
		Earnings       float64 `json:"earnings"`
	}{
		DurationHours:  session.DurationHours,
		RidesCompleted: session.TotalRides,
		Earnings:       float64(session.TotalEarnings) / 100, // если TotalEarnings хранится в центах
	}
	resp.Msg = "You are now offline"

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		h.log.Error("encode error", slog.String("request_id", reqId))
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

}

func (h *Handler) DriverOnline(w http.ResponseWriter, r *http.Request) {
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
		Latitude  float64 `json:"latitude"`
		Longitude float64 `json:"longitude"`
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

	reqId := getContextStringValueWithDefault(r.Context(), contextKeyReqId)

	sessionId, err := h.sessionService.Online(r.Context(), driverId, req.Latitude, req.Longitude)
	if err != nil {
		if errors.Is(err, errs.ErrNotFound) {
			http.Error(w, "you are not registered", http.StatusNotFound)
			return
		}
		if errors.Is(err, errs.ErrInvalidDriverStatus) {
			http.Error(w, "you are already online", http.StatusBadRequest)
			return
		}
		h.log.Error("start driver session error", slog.String("request_id", reqId), slog.Any("error", err))
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	var resp = struct {
		Status    string `json:"status"`
		SessionId string `json:"session_id"`
		Msg       string `json:"message"`
	}{
		Status:    string(models.DriverStatusAVAILABLE),
		SessionId: sessionId,
		Msg:       "You are now online and ready to accept rides",
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		h.log.Error("encode error", slog.String("request_id", reqId))
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

}
