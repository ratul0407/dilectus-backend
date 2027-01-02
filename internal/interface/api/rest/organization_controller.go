package rest

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/ratul0407/dilectus-go/internal/application/interfaces"
	"github.com/ratul0407/dilectus-go/internal/interface/api/rest/dto/request"
)

type OrganizationController struct {
	service interfaces.OrganizationService
}

func NewOrganizationController(c *gin.Engine, service interfaces.OrganizationService) *OrganizationController {
	controller := &OrganizationController{
		service: service,
	}
	return controller
}

func (oc *OrganizationController) CreateOrganization(c *gin.Context) {
	var req request.CreateOrganizationRequest
	if err := c.ShouldBind(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "failed to parse the body",
		})
		return
	}
	if _, err := uuid.Parse(req.RecruiterId); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid Recruiter Id",
		})
		return
	}
	// organizationCommand := req.ToC

}
