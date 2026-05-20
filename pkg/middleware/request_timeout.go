package middleware

import (
	"context"
	"time"

	"github.com/gin-gonic/gin"
)

// RequestContextTimeout returns middleware that attaches a derived
// context.WithTimeout to c.Request, so handlers and services using
// c.Request.Context() inherit a deadline. If d <= 0, the middleware is a
// no-op.
func RequestContextTimeout(d time.Duration) gin.HandlerFunc {
	if d <= 0 {
		return func(c *gin.Context) { c.Next() }
	}
	return func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), d)
		defer cancel()
		c.Request = c.Request.WithContext(ctx)
		c.Next()
	}
}
