package mapper

import (
	"github.com/ratul0407/dilectus-go/internal/application/common"
	"github.com/ratul0407/dilectus-go/internal/domain/entities"
)

func NewCandidateResultFromEntity(candidate *entities.Candidate) *common.CandidateResult {
	if candidate == nil {
		return nil
	}
	return &common.CandidateResult{
		Id:        candidate.Id,
		Name:      candidate.Name,
		Email:     candidate.Email,
		Password:  candidate.Password,
		Role:      candidate.Role,
		CreatedAt: candidate.CreatedAt,
		UpdatedAt: candidate.UpdatedAt,
		DeletedAt: candidate.DeletedAt,
	}
}
