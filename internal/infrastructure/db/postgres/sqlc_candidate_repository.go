package postgres

import (
	"context"
	"errors"
	"log"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/ratul0407/dilectus-go/internal/domain/entities"
	"github.com/ratul0407/dilectus-go/internal/domain/events/repositories"
	db "github.com/ratul0407/dilectus-go/internal/infrastructure/db/sqlc"
)

type SqlcCandidateRepository struct {
	pool    *pgxpool.Pool
	queries *db.Queries
}

func NewSqlcCandidateRepository(pool *pgxpool.Pool) repositories.CandidateRepository {
	return &SqlcCandidateRepository{pool: pool, queries: db.New(pool)}
}

func (repo *SqlcCandidateRepository) Create(ctx context.Context, candidate *entities.Candidate) (*entities.Candidate, error) {
	tx, err := repo.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	qtx := repo.queries.WithTx(tx)
	if _, err := qtx.CreateUser(ctx, db.CreateUserParams{
		ID: candidate.Id,
		Name: pgtype.Text{
			String: candidate.Name,
			Valid:  true,
		},
		Email:     candidate.Email.Value(),
		Password:  candidate.Password.String(),
		UserRole:  toDbUserRole(candidate.Role),
		CreatedAt: candidate.CreatedAt,
		UpdatedAt: candidate.UpdatedAt,
	}); err != nil {
		return nil, err
	}
	if err := insertOutboxEvents(ctx, qtx, candidate.PullEvents()); err != nil {
		return nil, err
	}
	row, err := qtx.GetUsersById(ctx, candidate.Id)
	if err != nil {
		return nil, err
	}
	created, err := candidateFromRow(row.ID, row.Name.String, row.Email, row.Password, row.UserRole, row.CreatedAt, row.UpdatedAt)

	if err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return created, nil

}

func (repo *SqlcCandidateRepository) FindById(ctx context.Context, id uuid.UUID) (*entities.Candidate, error) {
	row, err := repo.queries.GetUsersById(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return candidateFromRow(row.ID, row.Name.String, row.Email, row.Password, row.UserRole, row.CreatedAt, row.UpdatedAt)
}

func (repo *SqlcCandidateRepository) GetAllCandidates(ctx context.Context, limit int32, offset int32) ([]*entities.Candidate, error) {
	row, err := repo.queries.GetAllUsers(ctx, db.GetAllUsersParams{
		Limit:  limit,
		Offset: offset,
	})
	log.Println(row, "from line 84")
	if err != nil {
		return nil, err
	}
	result := make([]*entities.Candidate, 0)
	for _, v := range row {
		c, err := candidateFromRow(v.ID, v.Name.String, v.Email, v.Password, v.UserRole, v.CreatedAt, v.UpdatedAt)
		if err != nil {
			return nil, err
		}
		result = append(result, c)
	}
	return result, nil

}

func candidateFromRow(id uuid.UUID, name string, email string, password string, role db.UserRole, createdAt time.Time, updateAt time.Time) (*entities.Candidate, error) {
	candidateEmail, err := entities.NewEmail(email)
	if err != nil {
		return nil, err
	}
	candidatePassword, err := entities.NewPasswordHash(password)
	if err != nil {
		return nil, err
	}
	return &entities.Candidate{
		Id:        id,
		Name:      name,
		Email:     candidateEmail,
		Password:  candidatePassword,
		Role:      toDomainUserRole(role),
		CreatedAt: createdAt,
		UpdatedAt: updateAt,
	}, nil
}
