package rest

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/ratul0407/dilectus-go/internal/application/interfaces"
	"github.com/ratul0407/dilectus-go/internal/application/query"
	"github.com/ratul0407/dilectus-go/internal/interface/api/rest/dto/mapper"
	"github.com/ratul0407/dilectus-go/internal/interface/api/rest/dto/request"
)

type CandidateController struct {
	service interfaces.CandidateService
}

func NewCandidateController(c *gin.Engine, service interfaces.CandidateService) *CandidateController {
	controller := &CandidateController{
		service: service,
	}
	g := c.Group("/api/v1/candidate")
	g.POST("", controller.CreateCandidateController)
	g.GET(":id", controller.GetCandidateByIdController)
	return controller
}

func (cc *CandidateController) CreateCandidateController(c *gin.Context) {
	var createCandidateRequest request.CreateCandidateRequest
	if err := c.ShouldBind(&createCandidateRequest); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Failed to parse request body",
		})
		return
	}
	candidateCommand, err := createCandidateRequest.ToCreateCandidateCommand()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid product Id format",
		})
		return
	}
	candidateCommand.IdempotencyKey = idempotencyKey(c, candidateCommand.IdempotencyKey)
	result, err := cc.service.CreateCandidate(c.Request.Context(), candidateCommand)
	if err != nil {
		WriteCommandError(c, err, "Failed to create candidate")
		return
	}
	response := mapper.ToCandidateResponse(result.Result)
	c.JSON(http.StatusCreated, response)
}

func (cc *CandidateController) GetCandidateByIdController(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid Candidate Id format",
		})
		return
	}
	candidate, err := cc.service.FindCandidateById(c.Request.Context(), &query.GetCandidateByIdQuery{Id: id})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to fetch candidate",
		})
		return
	}
	if candidate == nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Candidate not found",
		})
		return
	}
	response := mapper.ToCandidateResponse(candidate.Result)
	c.JSON(http.StatusOK, response)

}
