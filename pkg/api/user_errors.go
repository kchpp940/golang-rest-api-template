package api

import (
	"errors"
	"net/http"

	"golang-rest-api-template/pkg/httperr"
	"golang-rest-api-template/pkg/service"

	"github.com/gin-gonic/gin"
)

func writeLoginError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrInvalidLogin):
		httperr.Write(c, http.StatusUnauthorized, "Invalid username or password")
	case errors.Is(err, service.ErrLoginDB), errors.Is(err, service.ErrTokenGenerate):
		httperr.Write(c, http.StatusInternalServerError, "Internal Server Error")
	default:
		httperr.Write(c, http.StatusInternalServerError, "Internal Server Error")
	}
}

func writeRegisterError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrRegisterConflict):
		httperr.Write(c, http.StatusConflict, "username already taken")
	case errors.Is(err, service.ErrRegisterHash), errors.Is(err, service.ErrRegisterSave):
		httperr.Write(c, http.StatusInternalServerError, "Could not save user")
	default:
		httperr.Write(c, http.StatusInternalServerError, "Could not save user")
	}
}
