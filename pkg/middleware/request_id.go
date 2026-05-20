package middleware

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"strings"

	"golang-rest-api-template/pkg/requestid"

	"github.com/gin-gonic/gin"
)

func newRequestID() string {
	var b [16]byte
	_, err := rand.Read(b[:])
	if err != nil {
		return ""
	}

	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80

	buf := make([]byte, 36)
	hex.Encode(buf[0:8], b[0:4])
	buf[8] = '-'
	hex.Encode(buf[9:13], b[4:6])
	buf[13] = '-'
	hex.Encode(buf[14:18], b[6:8])
	buf[18] = '-'
	hex.Encode(buf[19:23], b[8:10])
	buf[23] = '-'
	hex.Encode(buf[24:36], b[10:16])
	return string(buf)
}

func RequestID() gin.HandlerFunc {
	return func(c *gin.Context) {
		requestID := strings.TrimSpace(c.GetHeader(requestid.Header))
		if requestID == "" {
			requestID = newRequestID()
		}

		if requestID == "" {
			requestID = "unknown"
		}

		c.Set(requestid.GinKey, requestID)
		c.Header(requestid.Header, requestID)
		c.Request = c.Request.WithContext(requestid.WithContext(c.Request.Context(), requestID))

		c.Next()
	}
}

func GetRequestID(c *gin.Context) string {
	return requestid.GetFromGin(c)
}

func GetRequestIDFromContext(ctx context.Context) string {
	return requestid.GetFromContext(ctx)
}
