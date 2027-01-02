package entities

import (
	"time"

	"github.com/google/uuid"
	"github.com/ratul0407/dilectus-go/internal/domain/events"
)

type Organization struct {
	Id        uuid.UUID
	Name      string
	Bio       string
	CreatedAt time.Time
	UpdatedAt time.Time

	domainEvents []events.DomainEvent
}

func NewOrganization(id uuid.UUID, name, bio string) *Organization {
	cur_time := time.Now()
	return &Organization{
		Id:        uuid.Must(uuid.NewV7()),
		Name:      name,
		Bio:       bio,
		CreatedAt: cur_time,
		UpdatedAt: cur_time,
	}
}

func (o *Organization) PullEvents() []events.DomainEvent {
	pulled := o.domainEvents
	o.domainEvents = nil
	return pulled
}
