package repositories

import (
	"context"

	"github.com/google/uuid"
	"github.com/ratul0407/dilectus-go/internal/domain/entities"
)

type CandidateRepository interface {
	Create(ctx context.Context, candidate *entities.Candidate) (*entities.Candidate, error)
	FindById(ctx context.Context, id uuid.UUID) (*entities.Candidate, error)
	GetAllCandidates(ctx context.Context, limit int32, offset int32) ([]*entities.Candidate, error)
}
