package api

import (
	"net/http"
	"strconv"
	"strings"

	"golang-rest-api-template/pkg/httperr"
	"golang-rest-api-template/pkg/middleware"

	"github.com/gin-gonic/gin"
)

const (
	findBooksMinLimit = 1
	findBooksMaxLimit = 100
)

func parseIDParam(c *gin.Context) (uint, bool) {
	if c == nil {
		return 0, false
	}
	value := c.Param("id")
	id, err := strconv.ParseUint(value, 10, strconv.IntSize)
	if err != nil {
		httperr.Write(c, http.StatusBadRequest, "Invalid id format")
		return 0, false
	}
	return uint(id), true
}

func parseOffsetLimit(c *gin.Context) (offset, limit int, ok bool) {
	offsetQuery := strings.TrimSpace(c.DefaultQuery("offset", "0"))
	limitQuery := strings.TrimSpace(c.DefaultQuery("limit", "10"))

	o, err := strconv.Atoi(offsetQuery)
	if err != nil {
		httperr.Write(c, http.StatusBadRequest, "Invalid offset format")
		return 0, 0, false
	}
	l, err := strconv.Atoi(limitQuery)
	if err != nil {
		httperr.Write(c, http.StatusBadRequest, "Invalid limit format")
		return 0, 0, false
	}
	if o < 0 {
		httperr.Write(c, http.StatusBadRequest, "offset must be >= 0")
		return 0, 0, false
	}
	if l < findBooksMinLimit {
		httperr.Write(c, http.StatusBadRequest, "limit must be at least 1")
		return 0, 0, false
	}
	if l > findBooksMaxLimit {
		l = findBooksMaxLimit
	}
	return o, l, true
}

func contextUserID(c *gin.Context) (uint, bool) {
	if c == nil {
		return 0, false
	}
	v, ok := c.Get(middleware.ContextUserID)
	if !ok {
		return 0, false
	}
	id, ok := v.(uint)
	return id, ok && id > 0
}
