package httperr

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"golang-rest-api-template/pkg/requestid"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestWrite(t *testing.T) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Set(requestid.GinKey, "test-request-123")
	Write(c, http.StatusTeapot, "short and stout")
	assert.Equal(t, http.StatusTeapot, w.Code)
	var body ErrorBody
	assert.NoError(t, json.NewDecoder(w.Body).Decode(&body))
	assert.Equal(t, "short and stout", body.Error)
	assert.Equal(t, "test-request-123", body.RequestID)
}

func TestAbort(t *testing.T) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Set(requestid.GinKey, "test-request-456")
	Abort(c, http.StatusForbidden, "nope")
	assert.Equal(t, http.StatusForbidden, w.Code)
	assert.True(t, c.IsAborted())
	var body ErrorBody
	assert.NoError(t, json.NewDecoder(w.Body).Decode(&body))
	assert.Equal(t, "nope", body.Error)
	assert.Equal(t, "test-request-456", body.RequestID)
}

func TestWriteNoRequestID(t *testing.T) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	Write(c, http.StatusBadRequest, "bad")
	assert.Equal(t, http.StatusBadRequest, w.Code)
	var body ErrorBody
	assert.NoError(t, json.NewDecoder(w.Body).Decode(&body))
	assert.Equal(t, "bad", body.Error)
	assert.Empty(t, body.RequestID)
}
