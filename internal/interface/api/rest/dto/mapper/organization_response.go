package mapper

import (
	"github.com/ratul0407/dilectus-go/internal/application/common"
	"github.com/ratul0407/dilectus-go/internal/interface/api/rest/dto/response"
)

func ToOrganizationResponse(org *common.OrganizationResult) *response.OrganizationResponse {
	return &response.OrganizationResponse{
		Id:        org.Id.String(),
		Name:      org.Name,
		Bio:       org.Bio,
		CreatedAt: org.CreatedAt,
		UpdatedAt: org.UpdatedAt,
	}
}
