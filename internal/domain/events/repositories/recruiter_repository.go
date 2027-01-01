package repositories

import (
	"context"

	"github.com/google/uuid"
	"github.com/ratul0407/dilectus-go/internal/domain/entities"
)

type RecruiterRepository interface {
	Create(ctx context.Context, recruiter *entities.Recruiter) (*entities.Recruiter, error)
	FindById(ctx context.Context, id uuid.UUID) (*entities.Recruiter, error)
}
