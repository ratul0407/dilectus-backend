package entities

import (
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/ratul0407/dilectus-go/internal/domain/events"
)

type CandidateRole string

const (
	RoleCandidate CandidateRole = "candidate"
)

type Candidate struct {
	Id        uuid.UUID
	Name      string
	Email     Email
	Password  Password
	Role      CandidateRole
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt time.Time

	domainEvents []events.DomainEvent
}

func (c *Candidate) validate() error {
	if c.Name == "" {
		return fmt.Errorf("%w: name must not be empty", ErrValidation)
	}
	if c.Role != RoleCandidate {
		return fmt.Errorf("%w: role must be candidate", ErrValidation)
	}
	if c.CreatedAt.After(c.UpdatedAt) {
		return fmt.Errorf("%w: created_at must be before updated_at", ErrValidation)
	}
	return nil
}

func NewCandidate(name string, email Email, password Password) *Candidate {
	candidate := &Candidate{
		Id:        uuid.Must(uuid.NewV7()),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name:      name,
		Email:     email,
		Password:  password,
	}
	return candidate
}

func (c *Candidate) recordEvent(event events.DomainEvent) {
	c.domainEvents = append(c.domainEvents, event)
}

func (c *Candidate) pullEvents() []events.DomainEvent {
	pulled := c.domainEvents
	c.domainEvents = nil
	return pulled
}

func (c *Candidate) apply(change func(*Candidate)) error {
	updated := *c
	change(&updated)
	updated.UpdatedAt = time.Now()
	if err := updated.validate(); err != nil {
		return err
	}
	*c = updated
	return nil
}
