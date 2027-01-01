package services

import (
	"context"

	"github.com/ratul0407/dilectus-go/internal/application/command"
	"github.com/ratul0407/dilectus-go/internal/application/interfaces"
	"github.com/ratul0407/dilectus-go/internal/application/mapper"
	"github.com/ratul0407/dilectus-go/internal/domain/entities"
	"github.com/ratul0407/dilectus-go/internal/domain/events/repositories"
)

type RecruiterService struct {
	recruiterRepository   repositories.RecruiterRepository
	idempotencyRepository repositories.IdempotencyRepository
}

func NewRecruiterService(recruiterRepository repositories.RecruiterRepository, idempotencyRepository repositories.IdempotencyRepository) interfaces.RecruiterService {
	return &RecruiterService{
		recruiterRepository:   recruiterRepository,
		idempotencyRepository: idempotencyRepository,
	}
}

func (s *RecruiterService) CreateRecruiter(ctx context.Context, recruiterCommand *command.CreateRecruiterCommand) (*command.CreateRecruiterCommandResult, error) {
	return WithIdempotency(ctx, s.idempotencyRepository, recruiterCommand.IdempotencyKey, recruiterCommand, func() (*command.CreateRecruiterCommandResult, error) {
		var err error
		email, err := entities.NewEmail(recruiterCommand.Email)
		if err != nil {
			return nil, err
		}
		password, err := entities.NewPassword(recruiterCommand.Password)
		if err != nil {
			return nil, err
		}
		hashedPassword, err := HashPassword(password.String())
		if err != nil {
			return nil, err
		}

		hashedPasswordVo, err := entities.NewPasswordHash(hashedPassword)
		if err != nil {
			return nil, err
		}

		newUser := entities.NewUser(recruiterCommand.Name, email, hashedPasswordVo)
		newRecruiter, err := entities.NewRecruiter(newUser)
		if err != nil {
			return nil, err
		}
		if _, err := s.recruiterRepository.Create(ctx, newRecruiter); err != nil {
			return nil, err
		}
		return &command.CreateRecruiterCommandResult{
			Result: mapper.NewRecruiterResultFromEntity(newRecruiter),
		}, nil
	})
}
