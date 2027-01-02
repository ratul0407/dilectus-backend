package interfaces

import (
	"context"

	"github.com/ratul0407/dilectus-go/internal/application/command"
)

type OrganizationService interface {
	CreateOrganization(ctx context.Context, command *command.CreateOrganizationCommand) (*command.CreateOrganizationCommandResult, error)
}
