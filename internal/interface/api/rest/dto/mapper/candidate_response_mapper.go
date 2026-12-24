package mapper

import (
	"github.com/ratul0407/dilectus-go/internal/application/common"
	"github.com/ratul0407/dilectus-go/internal/interface/api/rest/dto/response"
)

func ToCandidateResponse(candidate *common.CandidateResult) *response.CandidateResponse {
	return &response.CandidateResponse{
		Id:        candidate.Id.String(),
		Name:      candidate.Name,
		Email:     candidate.Email.Value(),
		Role:      string(candidate.Role),
		CreatedAt: candidate.CreatedAt,
		UpdatedAt: candidate.UpdatedAt,
	}
}
