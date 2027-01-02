package server_test

import (
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/nawaphonOHM/whatever/v3/internal/rest/contracts"
)

// serverTestResponse is a minimal response fixture for external server tests.
type serverTestResponse struct {
	body   any
	status int
}

// StatusCode returns the configured fixture status.
func (response *serverTestResponse) StatusCode() int {
	return response.status
}

// Write renders either a status-only or JSON fixture response.
func (response *serverTestResponse) Write(c *gin.Context) {
	if response.body == nil {
		c.Status(response.status)
		return
	}
	c.JSON(response.status, response.body)
}

// WithHeader satisfies the response contract for fixtures without custom headers.
func (response *serverTestResponse) WithHeader(string, string) contracts.Response {
	return response
}

// WithHeaderInt satisfies the response contract for fixtures without custom headers.
func (response *serverTestResponse) WithHeaderInt(string, int) contracts.Response {
	return response
}

// WithHeaderStringer satisfies the response contract for fixtures without custom headers.
func (response *serverTestResponse) WithHeaderStringer(string, fmt.Stringer) contracts.Response {
	return response
}

// serverTestSuccessResponse mirrors the success JSON used by server tests.
type serverTestSuccessResponse[T any] struct {
	Data      T         `json:"data,omitempty"`
	Timestamp time.Time `json:"timestamp"`
	Success   bool      `json:"success"`
}

// serverTestNoContent returns a status-only response fixture.
func serverTestNoContent() contracts.Response {
	return &serverTestResponse{status: http.StatusNoContent}
}

// serverTestOK returns a successful JSON response fixture.
func serverTestOK(data any) contracts.Response {
	return &serverTestResponse{
		status: http.StatusOK,
		body: serverTestSuccessResponse[any]{
			Data:      data,
			Timestamp: time.Now().UTC(),
			Success:   true,
		},
	}
}