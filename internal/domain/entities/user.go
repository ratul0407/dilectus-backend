package entities

import (
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/ratul0407/dilectus-go/internal/domain/events"
)

type User struct {
	Id        uuid.UUID
	Name      string
	Email     Email
	Password  PasswordHash
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt time.Time

	domainEvents []events.DomainEvent
}

func (c *User) validate() error {
	if c.Name == "" {
		return fmt.Errorf("%w: name must not be empty", ErrValidation)
	}
	if c.CreatedAt.After(c.UpdatedAt) {
		return fmt.Errorf("%w: created_at must be before updated_at", ErrValidation)
	}
	return nil
}

func NewUser(name string, email Email, password PasswordHash) *User {
	cur_time := time.Now()
	user := &User{
		Id:        uuid.Must(uuid.NewV7()),
		CreatedAt: cur_time,
		UpdatedAt: cur_time,
		Name:      name,
		Email:     email,
		Password:  password,
	}
	return user
}

func (c *User) recordEvent(event events.DomainEvent) {
	c.domainEvents = append(c.domainEvents, event)
}

func (c *User) PullEvents() []events.DomainEvent {
	pulled := c.domainEvents
	c.domainEvents = nil
	return pulled
}

func (c *User) apply(change func(*User)) error {
	updated := *c
	change(&updated)
	updated.UpdatedAt = time.Now()
	if err := updated.validate(); err != nil {
		return err
	}
	*c = updated
	return nil
}
