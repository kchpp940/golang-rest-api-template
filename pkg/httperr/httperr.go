package httperr

import (
	"github.com/gin-gonic/gin"

	"golang-rest-api-template/pkg/contract"
)

// Write responds with a JSON error body and the given HTTP status. The caller
// should return immediately after (handlers do not abort the Gin chain).
func Write(c *gin.Context, status int, message string) {
	if c == nil {
		return
	}
	c.JSON(status, contract.ErrorResponse{Error: message})
}

// Abort responds with a JSON error body, sets the HTTP status, and aborts
// the Gin chain so no later handlers run. Use in middleware.
func Abort(c *gin.Context, status int, message string) {
	if c == nil {
		return
	}
	c.AbortWithStatusJSON(status, contract.ErrorResponse{Error: message})
}
