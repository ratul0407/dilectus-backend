package rest

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/ratul0407/dilectus-go/internal/application/interfaces"
	"github.com/ratul0407/dilectus-go/internal/interface/api/rest/dto/mapper"
	"github.com/ratul0407/dilectus-go/internal/interface/api/rest/dto/request"
)

type OrganizationController struct {
	service interfaces.OrganizationService
}

func NewOrganizationController(c *gin.Engine, service interfaces.OrganizationService) *OrganizationController {
	controller := &OrganizationController{
		service: service,
	}
	g := c.Group("/api/v1/organization")
	g.POST("", controller.CreateOrganization)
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
	orgCommand, err := req.ToCreateOrganizationCommand()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid Recruiter body",
		})
		return
	}
	orgCommand.IdempotencyKey = idempotencyKey(c, orgCommand.IdempotencyKey)
	result, err := oc.service.CreateOrganization(c.Request.Context(), orgCommand)
	if err != nil {
		log.Println(err)
		WriteCommandError(c, err, "failed to create organization")
		return
	}
	response := mapper.ToOrganizationResponse(result.Result)
	c.JSON(http.StatusCreated, response)

}
