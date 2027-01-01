package mapper

import (
	"github.com/ratul0407/dilectus-go/internal/application/common"
	"github.com/ratul0407/dilectus-go/internal/interface/api/rest/dto/response"
)

func ToRecruiterResponse(recruiter *common.RecruiterResult) *response.RecruiterResponse {
	return &response.RecruiterResponse{
		Id:        recruiter.Id.String(),
		Name:      recruiter.Name,
		Email:     recruiter.Email.Value(),
		Role:      string(recruiter.Role),
		CreatedAt: recruiter.CreatedAt,
		UpdatedAt: recruiter.UpdatedAt,
	}
}
