package repositories

import (
	"context"

	"github.com/ratul0407/dilectus-go/internal/domain/entities"
)

type IdempotencyRepository interface {
	Reserve(ctx context.Context, record *entities.IdempotencyRecord) (bool, error)
	FindByKey(ctx context.Context, key string) (*entities.IdempotencyRecord, error)
	SetResponse(ctx context.Context, key string, response string, statusCode int16) error
	Delete(ctx context.Context, key string) error
}
