package interfaces

import (
	"context"

	"github.com/ratul0407/dilectus-go/internal/application/command"
)

type RecruiterService interface {
	CreateRecruiter(ctx context.Context, recruiterCommand *command.CreateRecruiterCommand) (*command.CreateRecruiterCommandResult, error)
}
