package common

import (
	"time"

	"github.com/google/uuid"
	"github.com/ratul0407/dilectus-go/internal/domain/entities"
)

type CandidateResult struct {
	Id        uuid.UUID
	Name      string
	Email     entities.Email
	Password  entities.Password
	Role      entities.CandidateRole
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt time.Time
}
