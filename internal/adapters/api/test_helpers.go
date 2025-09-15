package integration

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

// TestServer wraps the Gin engine for testing
type TestServer struct {
	*gin.Engine
}

// NewTestServer creates a new test server
func NewTestServer() *TestServer {
	// Create a Gin router
	gin.SetMode(gin.TestMode)
	router := gin.New()

	// Setup routes (simplified for testing)
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	return &TestServer{router}
}

// MakeRequest makes a request to the test server
func (ts *TestServer) MakeRequest(t *testing.T, method, url string, body interface{}) *httptest.ResponseRecorder {
	var req *http.Request

	if body != nil {
		jsonBody, err := json.Marshal(body)
		assert.NoError(t, err)
		req = httptest.NewRequest(method, url, bytes.NewBuffer(jsonBody))
		req.Header.Set("Content-Type", "application/json")
	} else {
		req = httptest.NewRequest(method, url, nil)
	}

	resp := httptest.NewRecorder()
	ts.ServeHTTP(resp, req)
	return resp
}