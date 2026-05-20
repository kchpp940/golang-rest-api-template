package httperr

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestWrite(t *testing.T) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	Write(c, http.StatusTeapot, "short and stout")
	assert.Equal(t, http.StatusTeapot, w.Code)
	var body ErrorBody
	assert.NoError(t, json.NewDecoder(w.Body).Decode(&body))
	assert.Equal(t, "short and stout", body.Error)
}

func TestAbort(t *testing.T) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	Abort(c, http.StatusForbidden, "nope")
	assert.Equal(t, http.StatusForbidden, w.Code)
	assert.True(t, c.IsAborted())
	var body ErrorBody
	assert.NoError(t, json.NewDecoder(w.Body).Decode(&body))
	assert.Equal(t, "nope", body.Error)
}

func TestIsRequestBodyTooLarge(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want bool
	}{
		{
			name: "nil error",
			err:  nil,
			want: false,
		},
		{
			name: "http: request body too large string",
			err:  errors.New("http: request body too large"),
			want: true,
		},
		{
			name: "wrapped request body too large",
			err:  errors.New("parse error: http: request body too large"),
			want: true,
		},
		{
			name: "other error",
			err:  errors.New("invalid JSON"),
			want: false,
		},
		{
			name: "validation error",
			err:  errors.New("field 'title' is required"),
			want: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, IsRequestBodyTooLarge(tt.err))
		})
	}
}

func TestWriteRequestBodyTooLarge(t *testing.T) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	WriteRequestBodyTooLarge(c)
	assert.Equal(t, http.StatusRequestEntityTooLarge, w.Code)
	var body ErrorBody
	assert.NoError(t, json.NewDecoder(w.Body).Decode(&body))
	assert.Equal(t, MessageRequestBodyTooLarge, body.Error)
	assert.False(t, c.IsAborted())
}

func TestAbortRequestBodyTooLarge(t *testing.T) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	AbortRequestBodyTooLarge(c)
	assert.Equal(t, http.StatusRequestEntityTooLarge, w.Code)
	assert.True(t, c.IsAborted())
	var body ErrorBody
	assert.NoError(t, json.NewDecoder(w.Body).Decode(&body))
	assert.Equal(t, MessageRequestBodyTooLarge, body.Error)
}
