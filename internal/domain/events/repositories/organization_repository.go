package repositories

import (
	"context"

	"github.com/google/uuid"
	"github.com/ratul0407/dilectus-go/internal/domain/entities"
)

type OrganizationRepository interface {
	Create(ctx context.Context, org *entities.Organization, recruiterId uuid.UUID) (*entities.Organization, error)
}
