package mapper

import (
	"github.com/ratul0407/dilectus-go/internal/application/common"
	"github.com/ratul0407/dilectus-go/internal/domain/entities"
)

func NewOrganizationFromEntity(organization *entities.Organization) *common.OrganizationResult {
	if organization == nil {
		return nil
	}
	return &common.OrganizationResult{
		Id:        organization.Id,
		Name:      organization.Name,
		Bio:       organization.Bio,
		CreatedAt: organization.CreatedAt,
		UpdatedAt: organization.UpdatedAt,
	}
}
