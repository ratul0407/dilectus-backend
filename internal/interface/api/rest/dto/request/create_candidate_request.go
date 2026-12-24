package request

import "github.com/ratul0407/dilectus-go/internal/application/command"

type CreateCandidateRequest struct {
	IdempotencyKey string `json:"idempotency_key"`
	Name           string `json:"name"`
	Email          string `json:"email"`
	Password       string `json:"password"`
}

func (req *CreateCandidateRequest) ToCreateCandidateCommand() (*command.CreateCandidateCommand, error) {
	return &command.CreateCandidateCommand{
		IdempotencyKey: req.IdempotencyKey,
		Name:           req.Name,
		Email:          req.Email,
		Password:       req.Password,
	}, nil
}
