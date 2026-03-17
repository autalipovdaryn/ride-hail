package handler

import (
	"context"
	"log/slog"
	"net/http"
	"runtime/debug"
	"strings"
	"time"

	"driver-service/internal/models"
	"driver-service/internal/uuid"
)

const (
	authorizationHeader = "Authorization"
	contextKeyUserId    = "userID"
	contextKeyUserRole  = "userRole"
	contextKeyReqId     = "request_id"
)

func (h *Handler) Recovery(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if err := recover(); err != nil {
				h.log.Error(
					"panic recovered",
					slog.Any("error", err),
					slog.String("stack", string(debug.Stack())))

				http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
				return
			}
		}()
		next.ServeHTTP(w, r)
	})
}

func (h *Handler) LogRequest(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		reqId := uuid.New()

		ctx := context.WithValue(r.Context(), contextKeyReqId, reqId)

		next.ServeHTTP(w, r.WithContext(ctx))

		h.log.Info(
			"request",
			slog.String("method", r.Method),
			slog.String("path", r.URL.Path),
			slog.String("remote", r.RemoteAddr),
			slog.String("request_id", reqId),
			slog.Int64("duration_ms", time.Since(start).Milliseconds()),
		)
	})
}

func (h *Handler) CheckToken(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token := r.Header.Get(authorizationHeader)
		if token == "" {
			h.log.Error("missed token")
			http.Error(w, "missed token", http.StatusUnauthorized)
			return
		}
		token = strings.TrimPrefix(token, "Bearer ")

		userId, role, err := h.userService.CheckToken(token)
		if err != nil {
			h.log.Error("invalid token", slog.Any("error", err))
			http.Error(w, "invalid token", http.StatusUnauthorized)
			return
		}
		if role != models.UserRoleDRIVER {
			h.log.Error("invalid token", slog.Any("error", err))
			http.Error(w, "invalid role", http.StatusUnauthorized)
			return
		}

		ctx := context.WithValue(r.Context(), contextKeyUserId, userId)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
