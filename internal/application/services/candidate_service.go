package services

import (
	"context"

	"github.com/ratul0407/dilectus-go/internal/application/command"
	"github.com/ratul0407/dilectus-go/internal/application/interfaces"
	"github.com/ratul0407/dilectus-go/internal/application/mapper"
	"github.com/ratul0407/dilectus-go/internal/application/query"
	"github.com/ratul0407/dilectus-go/internal/domain/entities"
	"github.com/ratul0407/dilectus-go/internal/domain/events/repositories"
)

type CandidateService struct {
	candidateRepository   repositories.CandidateRepository
	idempotencyRepository repositories.IdempotencyRepository
}

func NewCandidateService(candidateRepository repositories.CandidateRepository, idempotencyRepository repositories.IdempotencyRepository) interfaces.CandidateService {
	return &CandidateService{
		candidateRepository:   candidateRepository,
		idempotencyRepository: idempotencyRepository,
	}
}

func (s *CandidateService) CreateCandidate(ctx context.Context, candidateCommand *command.CreateCandidateCommand) (*command.CreateCandidateCommandResult, error) {
	return WithIdempotency(ctx, s.idempotencyRepository, candidateCommand.IdempotencyKey, candidateCommand, func() (*command.CreateCandidateCommandResult, error) {
		var err error
		email, err := entities.NewEmail(candidateCommand.Email)
		if err != nil {
			return nil, err
		}
		password, err := entities.NewPassword(candidateCommand.Password)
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

		newUser := entities.NewUser(candidateCommand.Name, email, hashedPasswordVo)
		newCandidate, err := entities.NewCandidate(newUser)
		if err != nil {
			return nil, err
		}
		if _, err := s.candidateRepository.Create(ctx, newCandidate); err != nil {
			return nil, err
		}
		return &command.CreateCandidateCommandResult{
			Result: mapper.NewCandidateResultFromEntity(newCandidate),
		}, nil
	})
}

func (s *CandidateService) FindCandidateById(ctx context.Context, candidateQuery *query.GetCandidateByIdQuery) (*query.GetCandidateByIdQueryResult, error) {
	c, err := s.candidateRepository.FindById(ctx, candidateQuery.Id)
	if err != nil {
		return nil, err
	}
	if c == nil {
		return nil, nil
	}
	var queryResult query.GetCandidateByIdQueryResult
	queryResult.Result = mapper.NewCandidateResultFromEntity(c)
	return &queryResult, nil
}

func (s *CandidateService) GetAllCandidates(ctx context.Context, candidateQuery *query.GetAllCandidatesQuery) (*query.GetAllCandidatesQueryResult, error) {
	c, err := s.candidateRepository.GetAllCandidates(ctx, candidateQuery.Limit, candidateQuery.Offset)
	if err != nil {
		return nil, err
	}
	var queryResult query.GetAllCandidatesQueryResult
	for _, v := range c {
		queryResult.Result = append(queryResult.Result, mapper.NewCandidateResultFromEntity(v))
	}
	return &queryResult, nil
}
