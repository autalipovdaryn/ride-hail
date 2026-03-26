package handler

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/mail"

	errs "driver-service/internal/errors"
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

func IsValidEmail(email string) bool {
	_, err := mail.ParseAddress(email)
	return err == nil
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		http.Error(w, "invalid input", http.StatusBadRequest)
		return
	}

	if !IsValidEmail(input.Email) {
		w.WriteHeader(http.StatusBadRequest)
		http.Error(w, "invalid email", http.StatusBadRequest)
		return
	}

	if input.Password == "" {
		w.WriteHeader(http.StatusBadRequest)
		http.Error(w, "password must not be empty", http.StatusBadRequest)
		return
	}

	userId, token, err := h.userService.LoginUser(r.Context(), input.Email, input.Password)
	if err != nil {
		switch {
		case errors.Is(err, errs.ErrNotFound):
			w.WriteHeader(http.StatusNotFound)
			http.NotFound(w, r)
			return
		case errors.Is(err, errs.ErrInvalidPassword):
			w.WriteHeader(http.StatusBadRequest)
			http.Error(w, "invalid password", http.StatusBadRequest)
			return
		default:
			w.WriteHeader(http.StatusInternalServerError)
			http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
			return
		}
	}

	var output struct {
		UserId      string `json:"id"`
		AccessToken string `json:"access_token"`
	}
	output.UserId = userId
	output.AccessToken = token

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(output); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": "Encode message error"})
		return
	}
}

func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		json.NewEncoder(w).Encode(map[string]string{"error": http.StatusText(http.StatusMethodNotAllowed)})
		return
	}

	var input struct {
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
	}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "invalid input"})
		return
	}

	if !IsValidEmail(input.Email) {

		http.Error(w, "invalid email", http.StatusBadRequest)
		return
	}

	if input.Role != string(models.UserRoleDRIVER) {

		http.Error(w, "invalid role", http.StatusBadRequest)
		return
	}

	if input.Password == "" {

		http.Error(w, "password must not be empty", http.StatusBadRequest)
		return
	}

	userId, accessToken, err := h.userService.RegisterUser(r.Context(), input.Email, input.Role, input.Password, input)
	if err != nil {
		h.log.Error("Create User error", slog.Any("error", err))
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": "registration error"})
		return
	}

	var output struct {
		UserId      string `json:"id"`
		AccessToken string `json:"access_token"`
	}

	output.UserId = userId
	output.AccessToken = accessToken

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	if err = json.NewEncoder(w).Encode(output); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": "Encode message error"})
		return
	}
}
