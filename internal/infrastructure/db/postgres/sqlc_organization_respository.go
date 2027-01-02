package postgres

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/ratul0407/dilectus-go/internal/domain/entities"
	"github.com/ratul0407/dilectus-go/internal/domain/events/repositories"
	db "github.com/ratul0407/dilectus-go/internal/infrastructure/db/sqlc"
)

type SqlcOrganizationRepository struct {
	pool    *pgxpool.Pool
	queries *db.Queries
}

func NewSqlcOrganizationRepository(pool *pgxpool.Pool) repositories.OrganizationRepository {
	return &SqlcOrganizationRepository{pool: pool, queries: db.New(pool)}
}

func (repo *SqlcOrganizationRepository) Create(ctx context.Context, org *entities.Organization, recruiterId uuid.UUID) (*entities.Organization, error) {
	tx, err := repo.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}

	defer func() { _ = tx.Rollback(ctx) }()
	qtx := repo.queries.WithTx(tx)
	if _, err := qtx.FindRecruiterById(ctx, recruiterId); err != nil {
		return nil, err
	}
	if _, err := qtx.CreateOrganization(ctx, db.CreateOrganizationParams{
		ID:        org.Id,
		Name:      org.Name,
		Bio:       org.Bio,
		CreatedAt: org.CreatedAt,
		UpdatedAt: org.UpdatedAt,
	}); err != nil {
		return nil, err
	}
	if err := insertOutboxEvents(ctx, qtx, org.PullEvents()); err != nil {
		return nil, err
	}
	cur_time := time.Now()

	if _, err := qtx.CreateOrganizationMember(ctx, db.CreateOrganizationMemberParams{
		ID:             uuid.Must(uuid.NewV7()),
		UserID:         recruiterId,
		OrganizationID: org.Id,
		MemberRole: db.NullMemberRole{
			MemberRole: db.MemberRoleAdmin,
			Valid:      true,
		},
		CreatedAt: cur_time,
		UpdatedAt: cur_time,
	}); err != nil {
		return nil, err
	}
	row, err := qtx.GetOrganizationById(ctx, org.Id)
	if err != nil {
		return nil, err
	}

	created := organizationToRow(row.ID, row.Name, row.Bio, row.CreatedAt, row.UpdatedAt)
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return created, nil
}

func organizationToRow(id uuid.UUID, name string, bio string, createdAt time.Time, updatedAt time.Time) *entities.Organization {
	return &entities.Organization{
		Id:        id,
		Name:      name,
		Bio:       bio,
		CreatedAt: createdAt,
		UpdatedAt: updatedAt,
	}
}
