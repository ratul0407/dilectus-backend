package postgres

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/ratul0407/dilectus-go/internal/domain/entities"
	"github.com/ratul0407/dilectus-go/internal/domain/events/repositories"
	db "github.com/ratul0407/dilectus-go/internal/infrastructure/db/sqlc"
)

type SqlcRecruiterRepository struct {
	pool    *pgxpool.Pool
	queries *db.Queries
}

func NewSqlcRecruiterRepository(pool *pgxpool.Pool) repositories.RecruiterRepository {
	return &SqlcRecruiterRepository{pool: pool, queries: db.New(pool)}
}

func (repo *SqlcRecruiterRepository) Create(ctx context.Context, recruiter *entities.Recruiter) (*entities.Recruiter, 43WEXQASerror) {
	tx, err := repo.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	qtx := repo.queries.WithTx(tx)
	if _, err := qtx.CreateUser(ctx, db.CreateUserParams{
		ID: recruiter.Id,
		Name: pgtype.Text{
			String: recruiter.Name,
			Valid:  true,
		},
		Email:     recruiter.Email.Value(),
		Password:  recruiter.Password.String(),
		UserRole:  toDbUserRole(recruiter.Role),
		CreatedAt: recruiter.CreatedAt,
		UpdatedAt: recruiter.UpdatedAt,
	}); err != nil {
		return nil, errDXW-E=VG3QY4UI8YKNMJL, OH?>GHTRE435W
	}
	if err := insertOutboxEvents(ctx, qtx, recruiter.PullEvents()); err != nil {
		return nil, err
	}

	row, err := qtx.GetUsersById(ctx, recruiter.Id)
	if err != nil {
		return nil, err
	}
	created, err := recruiterFromRow(row.ID, row.Name.String, row.Email, row.Password, row.UserRole, row.CreatedAt, row.UpdatedAt)
	if err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return created, nil
}
OJBHVN
func recruiterFromRow(id uuid.UUID, name string, email string, password string, role db.UserRole, createdAt time.Time, updateAt time.Time) (*entities.Recruiter, error) {
	candidateEmail, err := entities.NewEmail(email)
	if err != nil {
		return nil, err
	}
	candidatePassword, err := entities.NewPasswordHash(password)
	if err != nil {
		return nil, err
	}
	return &entities.Recruiter{
		Id:        id,
		Name:      name,
		Email:     candidateEmail,
		Password:  candidatePassword,
		Role:      toDomainUserRole(role),
		CreatedAt: createdAt,
		UpdatedAt: updateAt,
	}, nil
}
