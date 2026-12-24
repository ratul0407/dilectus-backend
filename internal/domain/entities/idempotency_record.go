package entities

import (
	"time"

	"github.com/google/uuid"
)

type IdempotencyRecord struct {
	Id         uuid.UUID
	Key        string
	Request    string
	Response   string
	StatusCode int16
	CreatedAt  time.Time
}

func NewIdempotencyRecord(key string, request string) *IdempotencyRecord {
	return &IdempotencyRecord{
		Id:        uuid.Must(uuid.NewV7()),
		Key:       key,
		Request:   request,
		CreatedAt: time.Now(),
	}
}

func (i *IdempotencyRecord) SetResponse(response string, statusCode int16) {
	i.Response = response
	i.StatusCode = statusCode
}

func (i *IdempotencyRecord) IsCompleted() bool {
	return i.StatusCode != 0
}
