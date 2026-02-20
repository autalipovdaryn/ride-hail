package models

type User struct {
	ID string

	Email        string
	Role         userRole
	Status       userStatus
	PasswordHash string
	Attrs        []byte
}

type userRole string

const (
	userRolePASSENGER = "PASSENGER"
	userRoleDRIVER    = "DRIVER"
	userRoleADMIN     = "ADMIN"
)

type userStatus string

const (
	userStatusACTIVE   = "ACTIVE"
	userStatusINACTIVE = "INACTIVE"
	userStatusBANNED   = "BANNED"
)
