package handler

import (
	"encoding/json"
	"log/slog"
	"net/http"
)

func (h *Handler) GetOverview(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	resp, err := h.overviewSrv.GetOverview(ctx)
	if err != nil {
		h.log.Error("get overview error", slog.Any("error", err))
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err = json.NewEncoder(w).Encode(resp); err != nil {
		h.log.Error("encode overview error", slog.Any("error", err))
	}
}
