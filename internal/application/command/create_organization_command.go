package command

import (
	"github.com/google/uuid"
	"github.com/ratul0407/dilectus-go/internal/application/common"
)

type CreateOrganizationCommand struct {
	IdempotencyKey string
	Id             uuid.UUID
	Name           string
	Bio            string
	RecruiterId    uuid.UUID
}

type CreateOrganizationCommandResult struct {
	Result *common.OrganizationResult
}
