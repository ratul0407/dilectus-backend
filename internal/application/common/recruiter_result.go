package common

import (
	"time"

	"github.com/google/uuid"
	"github.com/ratul0407/dilectus-go/internal/domain/entities"
)

type RecruiterResult struct {
	Id        uuid.UUID
	Name      string
	Email     entities.Email
	Role      entities.Role
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt time.Time
}
