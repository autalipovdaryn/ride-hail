package auth

import (
	"context"
	"crypto/sha1"
	"fmt"

	errs "admin-service/internal/errors"
	"admin-service/internal/models"
)

type userRepository interface {
	CreateUser(ctx context.Context, user models.User) (string, error)
	GetUserByEmail(ctx context.Context, email string) (models.User, error)
}

type tokenProvider interface {
	GenerateToken(userId string, role models.UserRole) (string, error)
	ParseToken(tokenStr string) (string, models.UserRole, error)
}

type authService struct {
	repository  userRepository
	jwtProvider tokenProvider
}

func NewService(repo userRepository, provider tokenProvider) *authService {
	return &authService{
		repository:  repo,
		jwtProvider: provider,
	}
}

func (s *authService) CheckToken(tokenStr string) (string, models.UserRole, error) {
	return s.jwtProvider.ParseToken(tokenStr)
}

func (s *authService) LoginUser(ctx context.Context, email, password string) (string, string, error) {
	user, err := s.repository.GetUserByEmail(ctx, email)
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

func (s *authService) RegisterUser(ctx context.Context, email, role, password string) (string, string, error) {
	parsedRole, err := models.ParseRole(role)
	if err != nil {
		return "", "", err
	}
	user := models.User{
		Email:        email,
		Role:         parsedRole,
		Status:       models.UserStatusACTIVE,
		PasswordHash: generateHashPassword(password),
	}

	userId, err := s.repository.CreateUser(ctx, user)
	if err != nil {
		return "", "", err
	}

	token, err := s.jwtProvider.GenerateToken(userId, parsedRole)
	if err != nil {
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
