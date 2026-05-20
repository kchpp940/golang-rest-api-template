package httperr

import (
	"golang-rest-api-template/pkg/requestid"

	"github.com/gin-gonic/gin"
)

type ErrorBody struct {
	Error     string `json:"error"`
	RequestID string `json:"request_id,omitempty"`
}

func Write(c *gin.Context, status int, message string) {
	if c == nil {
		return
	}
	c.JSON(status, ErrorBody{
		Error:     message,
		RequestID: requestid.GetFromGin(c),
	})
}

func Abort(c *gin.Context, status int, message string) {
	if c == nil {
		return
	}
	c.AbortWithStatusJSON(status, ErrorBody{
		Error:     message,
		RequestID: requestid.GetFromGin(c),
	})
}
