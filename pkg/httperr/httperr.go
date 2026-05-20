package httperr

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// ErrorBody is the standard JSON error envelope for this API: {"error":"..."}.
type ErrorBody struct {
	Error string `json:"error"`
}

// MessageRequestBodyTooLarge is the canonical error message for request body
// size limit violations.
const MessageRequestBodyTooLarge = "Request body too large"

// Write responds with a JSON error body and the given HTTP status. The caller
// should return immediately after (handlers do not abort the Gin chain).
func Write(c *gin.Context, status int, message string) {
	if c == nil {
		return
	}
	c.JSON(status, ErrorBody{Error: message})
}

// Abort responds with a JSON error body, sets the HTTP status, and aborts
// the Gin chain so no later handlers run. Use in middleware.
func Abort(c *gin.Context, status int, message string) {
	if c == nil {
		return
	}
	c.AbortWithStatusJSON(status, ErrorBody{Error: message})
}

// IsRequestBodyTooLarge reports whether err originates from the request body
// size limit (either via Content-Length check or http.MaxBytesReader during
// JSON parsing).
func IsRequestBodyTooLarge(err error) bool {
	if err == nil {
		return false
	}
	msg := err.Error()
	return strings.Contains(msg, "http: request body too large") ||
		strings.Contains(msg, "request body too large")
}

// WriteRequestBodyTooLarge writes the standard 413 response for oversized
// request bodies. Caller should return immediately.
func WriteRequestBodyTooLarge(c *gin.Context) {
	Write(c, http.StatusRequestEntityTooLarge, MessageRequestBodyTooLarge)
}

// AbortRequestBodyTooLarge writes the standard 413 response and aborts the
// Gin chain. Use in middleware.
func AbortRequestBodyTooLarge(c *gin.Context) {
	Abort(c, http.StatusRequestEntityTooLarge, MessageRequestBodyTooLarge)
}
