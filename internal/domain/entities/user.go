package entities

import (
	"time"

	"github.com/google/uuid"
)

type UserRole int

const (
	RoleCandidate UserRole = iota
	RoleRecruiter
)

type User struct {
	Id        uuid.UUID
	Name      string
	Email     Email
	Password  string
	UserRole  UserRole
	createdAt time.Time
	UpdatedAt time.Time
	DeletedAt time.Time
}

// func NewUser(name string, email Email, password Password) (User, error) {
// //
// // }
