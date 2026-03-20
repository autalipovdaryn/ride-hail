package errs

import "errors"

var (
	ErrNotFound        = errors.New("not found")
	ErrInvalidPassword = errors.New("invalid password")
	ErrInvalidEmail    = errors.New("invalid email")
	ErrInvalidToken    = errors.New("invalid token")
	ErrInvalidRequest  = errors.New("invalid request")
)
