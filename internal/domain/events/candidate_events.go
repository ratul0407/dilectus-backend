package events

import "github.com/google/uuid"

const CandidateCreatedEventName = "candidate.created"

type CandidateCreated struct {
	BaseEvent
	Name     string
	Email    string
	Password string
}

func NewCandidateCreated(candidateId uuid.UUID, name string, email string, password string) CandidateCreated {
	return CandidateCreated{
		BaseEvent: NewBaseEvent(candidateId),
		Name:      name,
		Email:     email,
		Password:  password,
	}
}

func (e CandidateCreated) EventName() string {
	return CandidateCreatedEventName
}
