package api

import (
	"net/http"

	"golang-rest-api-template/pkg/httperr"

	"github.com/gin-gonic/gin"
)

// MustBindJSON binds the JSON request body into T. On binding failure it
// writes a 400 response and returns the zero value with false; the caller
// should return immediately.
func MustBindJSON[T any](c *gin.Context) (T, bool) {
	var dest T
	if err := c.ShouldBindJSON(&dest); err != nil {
		httperr.Write(c, http.StatusBadRequest, err.Error())
		var zero T
		return zero, false
	}
	return dest, true
}
