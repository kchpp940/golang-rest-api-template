package httperr

import (
	"github.com/gin-gonic/gin"
	"golang-rest-api-template/pkg/contract"
)

func Write(c *gin.Context, status int, message string) {
	if c == nil {
		return
	}
	c.JSON(status, contract.ErrorResponse{Error: message})
}

func Abort(c *gin.Context, status int, message string) {
	if c == nil {
		return
	}
	c.AbortWithStatusJSON(status, contract.ErrorResponse{Error: message})
}
