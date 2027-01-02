package common

import (
	"time"

	"github.com/google/uuid"
)

type OrganizationResult struct {
	Id        uuid.UUID
	Name      string
	Bio       string
	CreatedAt time.Time
	UpdatedAt time.Time
}
