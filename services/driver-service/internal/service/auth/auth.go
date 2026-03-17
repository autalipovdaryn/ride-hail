package auth

import (
	"context"
	"crypto/sha1"
	"database/sql"
	"encoding/json"
	"fmt"

	errs "driver-service/internal/errors"
	"driver-service/internal/models"
)

type userRepository interface {
	CreateUser(ctx context.Context, tx *sql.Tx, user models.User) (string, error)
	GetUserByEmail(ctx context.Context, email string) (models.User, error)
}

type driverRepository interface {
	CreateDriver(ctx context.Context, tx *sql.Tx, driver models.Drivers) (string, error)
}

type tokenProvider interface {
	GenerateToken(userId string, role models.UserRole) (string, error)
	ParseToken(tokenStr string) (string, models.UserRole, error)
}

type authService struct {
	db          *sql.DB
	userRepo    userRepository
	driverRepo  driverRepository
	jwtProvider tokenProvider
}

func NewService(db *sql.DB, userRepo userRepository, driverRepo driverRepository, provider tokenProvider) *authService {
	return &authService{
		db:          db,
		userRepo:    userRepo,
		driverRepo:  driverRepo,
		jwtProvider: provider,
	}
}

func (s *authService) CheckToken(tokenStr string) (string, models.UserRole, error) {
	return s.jwtProvider.ParseToken(tokenStr)
}

func (s *authService) LoginUser(ctx context.Context, email, password string) (string, string, error) {
	user, err := s.userRepo.GetUserByEmail(ctx, email)
	if err != nil {
		return "", "", err
	}
	passHash := generateHashPassword(password)
	if user.PasswordHash != passHash {
		return "", "", errs.ErrInvalidPassword
	}

	token, err := s.jwtProvider.GenerateToken(user.ID, user.Role)
	if err != nil {
		return "", "", err
	}

	return user.ID, token, nil
}

func (s *authService) RegisterUser(ctx context.Context, email, role, password string, input struct {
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
},
) (string, string, error) {
	parsedRole, err := models.ParseRole(role)
	if err != nil {
		return "", "", err
	}
	vType, err := models.ParseVehicleType(input.Rate)
	if err != nil {
		return "", "", err
	}

	vehicleAttrs := models.Vehicle{
		VehicleMake:  input.VehicleMake,
		VehicleModel: input.VehicleModel,
		VehicleColor: input.VehicleColor,
		VehiclePlate: input.VehiclePlate,
		VehicleYear:  input.VehicleYear,
	}

	vehicleAttrsBody, err := json.Marshal(vehicleAttrs)
	if err != nil {
		return "", "", fmt.Errorf("Marshal error: %w", err)
	}

	user := models.User{
		Email:        email,
		Role:         parsedRole,
		Status:       models.UserStatusACTIVE,
		PasswordHash: generateHashPassword(password),
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return "", "", fmt.Errorf("begin tranzactions error: %w", err)
	}
	defer tx.Rollback()

	// TODO: change to tx
	userId, err := s.userRepo.CreateUser(ctx, tx, user)
	if err != nil {
		return "", "", err
	}

	driver := models.Drivers{
		ID:            userId,
		LicenseNumber: input.LicenseNumber,
		Rate:          vType,
		VehicleAttrs:  vehicleAttrsBody,
		Status:        models.DriverStatusAVAILABLE,
	}

	_, err = s.driverRepo.CreateDriver(ctx, tx, driver)
	if err != nil {
		return "", "", err
	}

	// TODO: s.userRepo.StartSessions(ctx, tx, driver)

	token, err := s.jwtProvider.GenerateToken(userId, parsedRole)
	if err != nil {
		return "", "", err
	}

	if err = tx.Commit(); err != nil {
		return "", "", err
	}

	return userId, token, nil
}

const salt = "sad6g16565sd"

func generateHashPassword(password string) string {
	hash := sha1.New()
	hash.Write([]byte(password))
	return fmt.Sprintf("%x", hash.Sum([]byte(salt)))
}
