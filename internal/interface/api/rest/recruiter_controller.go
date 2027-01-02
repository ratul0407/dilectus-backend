package rest

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/ratul0407/dilectus-go/internal/application/interfaces"
	"github.com/ratul0407/dilectus-go/internal/interface/api/rest/dto/mapper"
	"github.com/ratul0407/dilectus-go/internal/interface/api/rest/dto/request"
)

type RecruiterController struct {
	service interfaces.RecruiterService
}

func NewRecruiterController(c *gin.Engine, service interfaces.RecruiterService) *RecruiterController {
	controller := &RecruiterController{
		service: service,
	}
	g := c.Group("/api/v1/recruiter")
	g.POST("", controller.CreateRecruiter)
	return controller
}

func (rc *RecruiterController) CreateRecruiter(c *gin.Context) {
	var req request.CreateRecruiterRequest
	if err := c.ShouldBind(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Failed to parse the request body",
		})
		return
	}
	recruiterCommand, err := req.ToRecruiterCommand()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid Recruiter body",
		})
		return
	}

	recruiterCommand.IdempotencyKey = idempotencyKey(c, recruiterCommand.IdempotencyKey)
	result, err := rc.service.CreateRecruiter(c.Request.Context(), recruiterCommand)
	if err != nil {
		WriteCommandError(c, err, "failed to create recruiter")
		return
	}
	response := mapper.ToRecruiterResponse(result.Result)
	c.JSON(http.StatusCreated, response)
}
