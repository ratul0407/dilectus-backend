package mapper

import (
	"github.com/ratul0407/dilectus-go/internal/application/common"
	"github.com/ratul0407/dilectus-go/internal/domain/entities"
)

func NewRecruiterResultFromEntity(recruiter *entities.Recruiter) *common.RecruiterResult {
	if recruiter == nil {
		return nil
	}
	return &common.RecruiterResult{
		Id:        recruiter.Id,
		Name:      recruiter.Name,
		Email:     recruiter.Email,
		Role:      recruiter.Role,
		CreatedAt: recruiter.CreatedAt,
		UpdatedAt: recruiter.UpdatedAt,
		DeletedAt: recruiter.DeletedAt,
	}
}
