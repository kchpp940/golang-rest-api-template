package httpresp

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"golang-rest-api-template/pkg/contract"
)

func OK[T any](c *gin.Context, data T) {
	if c == nil {
		return
	}
	c.JSON(http.StatusOK, contract.SuccessResponse[T]{Data: data})
}

func Created[T any](c *gin.Context, data T) {
	if c == nil {
		return
	}
	c.JSON(http.StatusCreated, contract.SuccessResponse[T]{Data: data})
}
