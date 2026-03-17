package provider

import (
	"time"

	errs "driver-service/internal/errors"
	"driver-service/internal/models"

	"github.com/golang-jwt/jwt/v5"
)

type jwtProvider struct {
	secret []byte
	ttl    time.Duration
}

func NewJwtProvider(secret string, ttl time.Duration) *jwtProvider {
	return &jwtProvider{
		secret: []byte(secret),
		ttl:    ttl,
	}
}

type CustomClaims struct {
	UserId string          `json:"user_id"`
	Role   models.UserRole `json:"role"`
	jwt.RegisteredClaims
}

func (j *jwtProvider) GenerateToken(userId string, role models.UserRole) (string, error) {
	now := time.Now().UTC()
	claims := CustomClaims{
		UserId: userId,
		Role:   role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(now.Add(j.ttl)),
			IssuedAt:  jwt.NewNumericDate(now),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(j.secret)
}

func (j *jwtProvider) ParseToken(tokenStr string) (string, models.UserRole, error) {
	token, err := jwt.ParseWithClaims(tokenStr, &CustomClaims{}, func(t *jwt.Token) (any, error) { return j.secret, nil })
	if err != nil {
		return "", models.UserRoleNull, err
	}

	claims, ok := token.Claims.(*CustomClaims)
	if !ok || !token.Valid {
		return "", models.UserRoleNull, errs.ErrInvalidToken
	}

	return claims.UserId, claims.Role, nil
}
