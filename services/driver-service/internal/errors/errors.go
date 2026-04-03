package errs

import "errors"

var (
	ErrNotFound                 = errors.New("not found")
	ErrInvalidPassword          = errors.New("invalid password")
	ErrInvalidEmail             = errors.New("invalid email")
	ErrInvalidToken             = errors.New("invalid token")
	ErrInvalidRequest           = errors.New("invalid request")
	ErrNoDrivers                = errors.New("no drivers")
	ErrSendChannelIsFull        = errors.New("send channel is full")
	ErrClientNotConnected       = errors.New("client not connected")
	ErrInvalidMessageFormat     = errors.New("invalid message format")
	ErrCanNotAcceptRide         = errors.New("Ride Accepted or canceled or not exist")
	ErrInvalidDriverStatus      = errors.New("invalid driver status")
	ErrDuplicateCurrentLocation = errors.New("duplicate current location")
)
