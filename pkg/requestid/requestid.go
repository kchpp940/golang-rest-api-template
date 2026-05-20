package requestid

import (
	"context"

	"github.com/gin-gonic/gin"
)

const (
	Header = "X-Request-ID"

	GinKey = "request_id"
)

type contextKey struct{}

func GetFromGin(c *gin.Context) string {
	if c == nil {
		return ""
	}
	if v, ok := c.Get(GinKey); ok {
		if id, ok := v.(string); ok {
			return id
		}
	}
	return ""
}

func GetFromContext(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	if v := ctx.Value(contextKey{}); v != nil {
		if id, ok := v.(string); ok {
			return id
		}
	}
	return ""
}

func WithContext(ctx context.Context, id string) context.Context {
	if ctx == nil {
		return nil
	}
	return context.WithValue(ctx, contextKey{}, id)
}
