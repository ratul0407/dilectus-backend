package entities

import (
	"time"

	"github.com/google/uuid"
)

type Organization struct {
	Id        uuid.UUID
	Name      string
	Bio       string
	CreatedAt time.Time
	UpdatedAt time.Time
}

func NewOrganization(id uuid.UUID, name, bio string) *Organization {
	cur_time := time.Now()
	return &Organization{
		Id:        id,
		Name:      name,
		Bio:       bio,
		CreatedAt: cur_time,
		UpdatedAt: cur_time,
	}
}
