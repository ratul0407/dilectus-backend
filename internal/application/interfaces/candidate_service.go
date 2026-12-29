package interfaces

import (
	"context"

	"github.com/ratul0407/dilectus-go/internal/application/command"
	"github.com/ratul0407/dilectus-go/internal/application/query"
)

type CandidateService interface {
	CreateCandidate(ctx context.Context, candidateCommand *command.CreateCandidateCommand) (*command.CreateCandidateCommandResult, error)
	FindCandidateById(ctx context.Context, query *query.GetCandidateByIdQuery) (*query.GetCandidateByIdQueryResult, error)
	GetAllCandidates(ctx context.Context, query *query.GetAllCandidatesQuery) (*query.GetAllCandidatesQueryResult, error)
}
