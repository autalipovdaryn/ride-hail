package models

import "fmt"

type User struct {
	ID string

	Email        string
	Role         UserRole
	Status       UserStatus
	PasswordHash string
	Attrs        []byte
}

type UserRole string

const (
	UserRolePASSENGER UserRole = "PASSENGER"
	UserRoleDRIVER    UserRole = "DRIVER"
	UserRoleADMIN     UserRole = "ADMIN"
	UserRoleNull      UserRole = ""
)

func ParseRole(role string) (UserRole, error) {
	switch role {
	case string(UserRolePASSENGER):
		return UserRolePASSENGER, nil
	case string(UserRoleDRIVER):
		return UserRoleDRIVER, nil
	case string(UserRoleADMIN):
		return UserRoleADMIN, nil
	default:
		return "", fmt.Errorf("invalid user role: %v", role)
	}
}

type UserStatus string

const (
	UserStatusACTIVE   UserStatus = "ACTIVE"
	UserStatusINACTIVE UserStatus = "INACTIVE"
	UserStatusBANNED   UserStatus = "BANNED"
)
