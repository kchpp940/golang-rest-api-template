package middleware

import (
	"net/http"

	"golang-rest-api-template/pkg/httperr"

	"github.com/gin-gonic/gin"
)

// DefaultMaxRequestBodyBytes is used when MaxRequestBody is called with a
// non-positive limit or when the caller passes zero explicitly.
const DefaultMaxRequestBodyBytes int64 = 1 << 20 // 1 MiB

// MaxRequestBody returns middleware that caps how many bytes handlers may read
// from the request body for POST, PUT, and PATCH. Larger bodies yield HTTP 413
// (via http.MaxBytesReader) without buffering the entire payload in memory.
//
// Oversized request bodies (either via Content-Length header exceeding the
// limit or http.MaxBytesReader during JSON parsing) return HTTP 413 with the
// standard error body {"error":"Request body too large"}.
//
// Handlers detecting body-too-large errors from ShouldBindJSON should use
// httperr.IsRequestBodyTooLarge and httperr.WriteRequestBodyTooLarge.
func MaxRequestBody(maxBytes int64) gin.HandlerFunc {
	if maxBytes <= 0 {
		maxBytes = DefaultMaxRequestBodyBytes
	}
	return func(c *gin.Context) {
		switch c.Request.Method {
		case http.MethodPost, http.MethodPut, http.MethodPatch:
		default:
			c.Next()
			return
		}
		if c.Request.ContentLength > maxBytes {
			httperr.AbortRequestBodyTooLarge(c)
			return
		}
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxBytes)
		c.Next()
	}
}
