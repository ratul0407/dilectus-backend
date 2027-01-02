package request

import "github.com/ratul0407/dilectus-go/internal/application/command"

type CreateOrganizationRequest struct {
	IdempotencyKey string `json:"idempotency_key"`
	RecruiterId    string `json:"recruiter_id"`
	Name           string `json:"name"`
	Bio            string `json:"bio"`
}

func ToCreateOrganizationCommand(req *CreateOrganizationRequest) (*command.CreateOrganizationCommand, error) {
	return &command.CreateOrganizationCommand{
		IdempotencyKey: req.IdempotencyKey,
		Name:           req.Name,
		Bio:            req.Bio,
	}, nil

}
