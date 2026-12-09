package model

import "errors"

var ErrSessionNotFound = errors.New("session not found")
var ErrUserDisabled = errors.New("user disabled")
var ErrInvalidIdentity = errors.New("Keycloak identity was rejected")

type Role string

const (
	RoleAdmin   Role = "admin"
	RoleTeacher Role = "teacher"
	RoleStudent Role = "student"
)

type User struct {
	ID        string  `json:"keycloakId"`
	FullName  *string `json:"fullName"`
	FirstName *string `json:"firstName"`
	LastName  *string `json:"lastName"`
	Email     *string `json:"email"`
	Role      Role    `json:"role"`
	GroupID   *string `json:"groupId"`
}

type Identity struct {
	ID        string
	FullName  *string
	FirstName *string
	LastName  *string
	Email     *string
	Groups    []string
}
