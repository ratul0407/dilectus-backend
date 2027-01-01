package command

import (
	"github.com/google/uuid"
	"github.com/ratul0407/dilectus-go/internal/application/common"
)

type CreateRecruiterCommand struct {
	IdempotencyKey string
	Id             uuid.UUID
	Name           string
	Email          string
	Password       string
}

type CreateRecruiterCommandResult struct {
	Result *common.RecruiterResult
}
