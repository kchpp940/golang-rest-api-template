package api

import (
	"net/http"

	"golang-rest-api-template/pkg/cache"
	"golang-rest-api-template/pkg/httperr"
	"golang-rest-api-template/pkg/httpresp"
	"golang-rest-api-template/pkg/models"
	"golang-rest-api-template/pkg/repository"
	"golang-rest-api-template/pkg/service"

	"github.com/gin-gonic/gin"
)

// BookHandler defines Gin handlers for book routes (HTTP layer only; persistence
// lives in pkg/repository).
type BookHandler interface {
	Healthcheck(c *gin.Context)
	FindBooks(c *gin.Context)
	CreateBook(c *gin.Context)
	FindBook(c *gin.Context)
	UpdateBook(c *gin.Context)
	PatchBook(c *gin.Context)
	DeleteBook(c *gin.Context)
}

type bookHandler struct {
	svc *service.BookService
}

// NewBookHandler wires persistence and cache into book HTTP handlers.
func NewBookHandler(store repository.BookPersistence, redisClient cache.Cache) *bookHandler {
	return &bookHandler{svc: service.NewBookService(store, redisClient)}
}

// @BasePath /api/v1

// Healthcheck godoc
// @Summary ping example
// @Schemes
// @Description do ping
// @Tags example
// @Accept json
// @Produce json
// @Success 200 {object} models.HealthOKBody "Health payload in standard envelope"
// @Router / [get]
func (h *bookHandler) Healthcheck(c *gin.Context) {
	httpresp.OK(c, "ok")
}

// FindBooks godoc
// @Summary Get all books with pagination
// @Description Get a list of all books with optional pagination. List entries are keyed by a monotonic cache generation (no Redis KEYS) and canonical integer offset/limit after parsing (leading zeros and surrounding whitespace in query params do not fragment the cache). Concurrent cache misses for the same offset/limit and generation are coalesced (singleflight) so only one database read and Redis write runs per cache key.
// @Tags books
// @Security ApiKeyAuth
// @Produce json
// @Param offset query int false "Offset for pagination (must be >= 0)" default(0)
// @Param limit query int false "Limit for pagination (minimum 1, capped at 100)" default(10)
// @Success 200 {array} models.Book "Successfully retrieved list of books"
// @Failure 400 {string} string "Bad Request"
// @Failure 500 {string} string "Internal Server Error"
// @Router /books [get]
func (h *bookHandler) FindBooks(c *gin.Context) {
	offset, limit, ok := parseOffsetLimit(c)
	if !ok {
		return
	}
	books, err := h.svc.ListBooks(c.Request.Context(), offset, limit)
	if err != nil {
		writeListBooksError(c, err)
		return
	}
	httpresp.OK(c, books)
}

// CreateBook godoc
// @Summary Create a new book
// @Description Create a new book with the given input data
// @Tags books
// @Security ApiKeyAuth
// @Security JwtAuth
// @Accept  json
// @Produce  json
// @Param   input     body   models.CreateBook   true   "Create book object"
// @Success 201 {object} models.Book "Successfully created book"
// @Failure 400 {string} string "Bad Request"
// @Failure 401 {string} string "Unauthorized"
// @Failure 500 {string} string "Internal Server Error"
// @Router /books [post]
func (h *bookHandler) CreateBook(c *gin.Context) {
	ownerID, ok := contextUserID(c)
	if !ok {
		httperr.Write(c, http.StatusUnauthorized, "Unauthorized")
		return
	}
	input, ok := MustBindJSON[models.CreateBook](c)
	if !ok {
		return
	}
	book, err := h.svc.CreateBook(c.Request.Context(), ownerID, input.Title, input.Author)
	if err != nil {
		writeBookMutationError(c, err, "Failed to create book")
		return
	}
	httpresp.Created(c, book)
}

// FindBook godoc
// @Summary Find a book by ID
// @Description Get details of a book by its ID
// @Tags books
// @Security ApiKeyAuth
// @Produce json
// @Param id path string true "Book ID"
// @Success 200 {object} models.Book "Successfully retrieved book"
// @Failure 404 {string} string "Book not found"
// @Router /books/{id} [get]
func (h *bookHandler) FindBook(c *gin.Context) {
	id, ok := parseIDParam(c)
	if !ok {
		return
	}
	book, err := h.svc.GetBook(c.Request.Context(), id)
	if err != nil {
		writeBookReadError(c, err)
		return
	}
	httpresp.OK(c, book)
}

// UpdateBook godoc
// @Summary Replace a book by ID (PUT)
// @Description Replaces both title and author. Use PATCH for partial updates.
// @Tags books
// @Security ApiKeyAuth
// @Security JwtAuth
// @Accept  json
// @Produce  json
// @Param id path string true "Book ID"
// @Param input body models.ReplaceBook true "Full book fields"
// @Success 200 {object} models.Book "Successfully updated book"
// @Failure 400 {string} string "Bad Request"
// @Failure 401 {string} string "Unauthorized"
// @Failure 403 {string} string "Forbidden"
// @Failure 404 {string} string "book not found"
// @Failure 500 {string} string "Internal Server Error"
// @Router /books/{id} [put]
func (h *bookHandler) UpdateBook(c *gin.Context) {
	actorID, ok := contextUserID(c)
	if !ok {
		httperr.Write(c, http.StatusUnauthorized, "Unauthorized")
		return
	}
	input, ok := MustBindJSON[models.ReplaceBook](c)
	if !ok {
		return
	}
	id, ok := parseIDParam(c)
	if !ok {
		return
	}
	book, err := h.svc.ReplaceBook(c.Request.Context(), actorID, id, input.Title, input.Author)
	if err != nil {
		writeBookMutationError(c, err, "Failed to update book")
		return
	}
	httpresp.OK(c, book)
}

// PatchBook godoc
// @Summary Partially update a book by ID (PATCH)
// @Description Updates only fields present in the JSON body (at least one of title or author).
// @Tags books
// @Security ApiKeyAuth
// @Security JwtAuth
// @Accept  json
// @Produce  json
// @Param id path string true "Book ID"
// @Param input body models.PatchBook true "Fields to change"
// @Success 200 {object} models.Book "Successfully updated book"
// @Failure 400 {string} string "Bad Request"
// @Failure 401 {string} string "Unauthorized"
// @Failure 403 {string} string "Forbidden"
// @Failure 404 {string} string "book not found"
// @Failure 500 {string} string "Internal Server Error"
// @Router /books/{id} [patch]
func (h *bookHandler) PatchBook(c *gin.Context) {
	actorID, ok := contextUserID(c)
	if !ok {
		httperr.Write(c, http.StatusUnauthorized, "Unauthorized")
		return
	}
	id, ok := parseIDParam(c)
	if !ok {
		return
	}
	input, ok := MustBindJSON[models.PatchBook](c)
	if !ok {
		return
	}
	if input.Title == nil && input.Author == nil {
		httperr.Write(c, http.StatusBadRequest, "at least one of title or author is required")
		return
	}
	book, err := h.svc.PatchBook(c.Request.Context(), actorID, id, input.Title, input.Author)
	if err != nil {
		writeBookMutationError(c, err, "Failed to update book")
		return
	}
	httpresp.OK(c, book)
}

// DeleteBook godoc
// @Summary Delete a book by ID
// @Description Delete the book with the given ID
// @Tags books
// @Security ApiKeyAuth
// @Security JwtAuth
// @Produce json
// @Param id path string true "Book ID"
// @Success 204 "Successfully deleted book"
// @Failure 401 {string} string "Unauthorized"
// @Failure 403 {string} string "Forbidden"
// @Failure 404 {string} string "book not found"
// @Failure 500 {string} string "Internal Server Error"
// @Router /books/{id} [delete]
func (h *bookHandler) DeleteBook(c *gin.Context) {
	actorID, ok := contextUserID(c)
	if !ok {
		httperr.Write(c, http.StatusUnauthorized, "Unauthorized")
		return
	}
	id, ok := parseIDParam(c)
	if !ok {
		return
	}
	if err := h.svc.DeleteBook(c.Request.Context(), actorID, id); err != nil {
		writeBookMutationError(c, err, "Failed to delete book")
		return
	}
	c.Status(http.StatusNoContent)
}
