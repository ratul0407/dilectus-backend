package command

import (
	"github.com/google/uuid"
	"github.com/ratul0407/dilectus-go/internal/application/common"
)

type CreateCandidateCommand struct {
	IdempotencyKey string
	Id             uuid.UUID
	Name           string
	Email          string
	Password       string
}

type CreateCandidateCommandResult struct {
	Result *common.CandidateResult
}
