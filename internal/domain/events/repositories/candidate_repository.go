package repositories

import (
	"context"

	"github.com/ratul0407/dilectus-go/internal/domain/entities"
)

type CandidateRepository interface {
	Create(ctx context.Context, candidate *entities.Candidate) (*entities.Candidate, error)
}
