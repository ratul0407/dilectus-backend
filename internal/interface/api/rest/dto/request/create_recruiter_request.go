package request

import "github.com/ratul0407/dilectus-go/internal/application/command"

type CreateRecruiterRequest struct {
	IdempotencyKey string `json:"idempotency_key"`
	Name           string `json:"name"`
	Email          string `json:"email"`
	Password       string `json:"password"`
}

func (req *CreateRecruiterRequest) ToRecruiterCommand() (*command.CreateRecruiterCommand, error) {
	return &command.CreateRecruiterCommand{
		IdempotencyKey: req.IdempotencyKey,
		Name:           req.Name,
		Email:          req.Email,
		Password:       req.Password,
	}, nil
}
