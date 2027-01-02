package request

import (
	"github.com/google/uuid"
	"github.com/ratul0407/dilectus-go/internal/application/command"
)

type CreateOrganizationRequest struct {
	IdempotencyKey string `json:"idempotency_key"`
	RecruiterId    string `json:"recruiter_id"`
	Name           string `json:"name"`
	Bio            string `json:"bio"`
}

func (req *CreateOrganizationRequest) ToCreateOrganizationCommand() (*command.CreateOrganizationCommand, error) {
	recruiterId, err := uuid.Parse(req.RecruiterId)
	if err != nil {
		return nil, err
	}
	return &command.CreateOrganizationCommand{
		IdempotencyKey: req.IdempotencyKey,
		RecruiterId:    recruiterId,
		Name:           req.Name,
		Bio:            req.Bio,
	}, nil

}
