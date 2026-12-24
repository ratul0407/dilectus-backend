package interfaces

import (
	"context"

	"github.com/ratul0407/dilectus-go/internal/application/command"
)

type CandidateService interface {
	CreateCandidate(ctx context.Context, candidateCommand *command.CreateCandidateCommand) (*command.CreateCandidateCommandResult, error)
}
