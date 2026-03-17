package handler

import (
	"context"
	"log/slog"
	"net/http"

	"driver-service/internal/models"
)

type UserService interface {
	RegisterUser(ctx context.Context, email, role, password string, input struct {
		Email         string `json:"email"`
		Role          string `json:"role"`
		Password      string `json:"password"`
		LicenseNumber string `json:"license"`
		Rate          string `json:"vehicle_type"`
		VehicleMake   string `json:"vehicle_make"`
		VehicleModel  string `json:"vehicle_model"`
		VehicleColor  string `json:"vehicle_color"`
		VehiclePlate  string `json:"vehicle_plate"`
		VehicleYear   int    `json:"vehicle_year"`
	}) (string, string, error)
	LoginUser(ctx context.Context, email, password string) (string, string, error)
	CheckToken(tokenStr string) (string, models.UserRole, error)
}

type Handler struct {
	Addr        string
	userService UserService
	log         *slog.Logger
}

func New(addr string, userService UserService, log *slog.Logger) *Handler {
	return &Handler{
		Addr:        addr,
		userService: userService,
		log:         log,
	}
}

func (h *Handler) Router() *http.ServeMux {
	mux := http.NewServeMux()
	// auth

	mux.Handle("/drivers/users/rigister", h.Recovery(h.LogRequest(http.HandlerFunc(h.Register))))
	mux.Handle("/drivers/users/login", h.Recovery(h.LogRequest(http.HandlerFunc(h.Login))))

	return mux
}
