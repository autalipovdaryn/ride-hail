package handler

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"strconv"
)

func (h *Handler) GetActiveRides(w http.ResponseWriter, r *http.Request) {

	page := 1
	pageSize := 20

	if p := r.URL.Query().Get("page"); p != "" {
		var err error
		page, err = strconv.Atoi(p)
		if err != nil || page < 1 {
			http.Error(w, "bad request: invalid page", http.StatusBadRequest)
			return
		}
	}

	if ps := r.URL.Query().Get("page_size"); ps != "" {
		var err error
		pageSize, err = strconv.Atoi(ps)
		if err != nil || page < 1 {
			http.Error(w, "bad request: invalid pageSize", http.StatusBadRequest)
			return
		}
	}

	resp, err := h.service.GetActiveRides(
		r.Context(),
		page,
		pageSize,
	)

	if err != nil {
		h.log.Error("get active rides error", slog.Any("error", err))
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err = json.NewEncoder(w).Encode(resp); err != nil {
		h.log.Error("encode active rides error", slog.Any("error", err))
	}
}
