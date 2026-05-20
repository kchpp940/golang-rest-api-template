package api

import (
	"errors"
	"net/http"

	"golang-rest-api-template/pkg/httperr"
	"golang-rest-api-template/pkg/repository"
	"golang-rest-api-template/pkg/service"

	"github.com/gin-gonic/gin"
)

func writeListBooksError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrListBooksDB):
		httperr.Write(c, http.StatusInternalServerError, "Failed to list books")
	case errors.Is(err, service.ErrListBooksMarshal):
		httperr.Write(c, http.StatusInternalServerError, "Failed to marshal data")
	case errors.Is(err, service.ErrListBooksRedis):
		httperr.Write(c, http.StatusInternalServerError, "Failed to set cache")
	case errors.Is(err, service.ErrListBooksUnmarshal):
		httperr.Write(c, http.StatusInternalServerError, "Failed to unmarshal cached data")
	default:
		httperr.Write(c, http.StatusInternalServerError, "Failed to list books")
	}
}

func writeBookReadError(c *gin.Context, err error) {
	if repository.IsBookNotFound(err) {
		httperr.Write(c, http.StatusNotFound, "book not found")
		return
	}
	httperr.Write(c, http.StatusInternalServerError, "Failed to load book")
}

func writeBookMutationError(c *gin.Context, err error, serverMsg string) {
	if repository.IsBookNotFound(err) {
		httperr.Write(c, http.StatusNotFound, "book not found")
		return
	}
	if errors.Is(err, service.ErrBookForbidden) {
		httperr.Write(c, http.StatusForbidden, "forbidden")
		return
	}
	httperr.Write(c, http.StatusInternalServerError, serverMsg)
}
