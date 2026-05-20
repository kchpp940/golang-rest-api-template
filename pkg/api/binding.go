package api

import (
	"net/http"

	"golang-rest-api-template/pkg/httperr"

	"github.com/gin-gonic/gin"
)

// bindJSON parses the JSON request body into obj. It returns true on success
// and false on failure (in which case the appropriate error response has
// already been written to c, including 413 for oversized bodies).
func bindJSON(c *gin.Context, obj any) bool {
	if err := c.ShouldBindJSON(obj); err != nil {
		if httperr.IsRequestBodyTooLarge(err) {
			httperr.WriteRequestBodyTooLarge(c)
		} else {
			httperr.Write(c, http.StatusBadRequest, err.Error())
		}
		return false
	}
	return true
}
