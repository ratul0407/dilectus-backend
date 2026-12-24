package rest

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/ratul0407/dilectus-go/internal/domain/entities"
)

func WriteCommandError(c *gin.Context, err error, fallback string) {
	switch {
	case errors.Is(err, entities.ErrValidation):
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"error": fallback})
	}
}
