package services

import (
	"context"

	"github.com/ratul0407/dilectus-go/internal/application/command"
	"github.com/ratul0407/dilectus-go/internal/application/interfaces"
	"github.com/ratul0407/dilectus-go/internal/application/mapper"
	"github.com/ratul0407/dilectus-go/internal/domain/entities"
	"github.com/ratul0407/dilectus-go/internal/domain/events/repositories"
)

type OrganizationService struct {
	organizationRepository repositories.OrganizationRepository
	idempotencyRepository  repositories.IdempotencyRepository
}

func NewOrganizationService(organizationRepository repositories.OrganizationRepository, idempotencyRepository repositories.IdempotencyRepository) interfaces.OrganizationService {
	return &OrganizationService{
		organizationRepository: organizationRepository,
		idempotencyRepository:  idempotencyRepository,
	}
}

func (s *OrganizationService) CreateOrganization(ctx context.Context, CreateOrganizationCommand *command.CreateOrganizationCommand) (*command.CreateOrganizationCommandResult, error) {
	return WithIdempotency(ctx, s.idempotencyRepository, CreateOrganizationCommand.IdempotencyKey, CreateOrganizationCommand, func() (*command.CreateOrganizationCommandResult, error) {
		newOrganization := entities.NewOrganization(CreateOrganizationCommand.Id, CreateOrganizationCommand.Name, CreateOrganizationCommand.Bio)

		org, err := s.organizationRepository.Create(ctx, newOrganization, CreateOrganizationCommand.RecruiterId)
		if err != nil {
			return nil, err
		}

		return &command.CreateOrganizationCommandResult{
			Result: mapper.NewOrganizationFromEntity(org),
		}, nil
	})
}
