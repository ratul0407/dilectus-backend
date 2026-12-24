package rest

import "github.com/gin-gonic/gin"

const idempotencyHeader = "Idempotency-Key"

func idempotencyKey(c *gin.Context, bodyKey string) string {
	if header := c.GetHeader(idempotencyHeader); header != "" {
		return header
	}
	return bodyKey
}
