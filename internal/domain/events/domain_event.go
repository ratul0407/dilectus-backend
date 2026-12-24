package events

import (
	"time"

	"github.com/google/uuid"
)

type DomainEvent interface {
	EventId() uuid.UUID
	EventName() string
	OccurredAt() time.Time
	AggregateId() uuid.UUID
}

type BaseEvent struct {
	Id          uuid.UUID
	Aggregate   uuid.UUID
	OccurredAtT time.Time
}

func NewBaseEvent(aggregateId uuid.UUID) BaseEvent {
	return BaseEvent{
		Id:          uuid.Must(uuid.NewV7()),
		Aggregate:   aggregateId,
		OccurredAtT: time.Now(),
	}
}

func (e BaseEvent) EventId() uuid.UUID     { return e.Id }
func (e BaseEvent) AggregateId() uuid.UUID { return e.Aggregate }
func (e BaseEvent) OccurredAt() time.Time  { return e.OccurredAtT }
