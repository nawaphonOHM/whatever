// This is the text that must appear at the top of source files.

package server

import (
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/nawaphonOHM/whatever/v3/internal/rest/contracts"
)

type (
	// testSuccessResponse mirrors the public success response JSON shape.
	testSuccessResponse[T any] struct {
		Data      T         `json:"data,omitempty"`
		Timestamp time.Time `json:"timestamp"`
		Success   bool      `json:"success"`
	}

	// testResponse is a minimal response fixture for server tests.
	testResponse struct {
		headers map[string]string
		body    any
		status  int
	}
)

// StatusCode returns the fixture HTTP status code.
func (r *testResponse) StatusCode() int {
	return r.status
}

// WithHeader attaches a custom key-value header to the response.
func (r *testResponse) WithHeader(key, value string) contracts.Response {
	if r == nil {
		return r
	}

	contracts.SetHeader(&r.headers, key, value)

	return r
}

// WithHeaderInt attaches a custom header whose integer value is converted to string.
func (r *testResponse) WithHeaderInt(key string, value int) contracts.Response {
	if r == nil {
		return r
	}

	return r.WithHeader(key, strconv.Itoa(value))
}

// WithHeaderStringer attaches a custom header whose value is obtained from [fmt.Stringer].
func (r *testResponse) WithHeaderStringer(key string, value fmt.Stringer) contracts.Response {
	if r == nil {
		return r
	}

	return applyTestHeaderStringer(r, key, value)
}

// applyTestHeaderStringer adds a header when the stringer can be safely evaluated.
func applyTestHeaderStringer(r *testResponse, key string, value fmt.Stringer) contracts.Response {
	str, ok := contracts.SafeStringer(value)
	if !ok {
		return r
	}

	return r.WithHeader(key, str)
}

// Write writes the fixture response to the Gin context.
func (r *testResponse) Write(c *gin.Context) {
	if !canWriteTestResponse(c, r) {
		return
	}

	contracts.WriteHeaders(c, r.headers)
	writeTestResponseBody(c, r.status, r.body)
}

// canWriteTestResponse reports whether both the context and response are non-nil.
func canWriteTestResponse(c *gin.Context, r *testResponse) bool {
	if c == nil {
		return false
	}

	return r != nil
}

// writeTestResponseBody writes a status alone or a JSON body with that status.
func writeTestResponseBody(c *gin.Context, status int, body any) {
	if body == nil {
		c.Status(status)

		return
	}

	c.JSON(status, body)
}

// testNoContent returns a no-content response fixture.
func testNoContent() contracts.Response {
	return &testResponse{status: http.StatusNoContent}
}

// testOK returns a successful JSON response fixture containing data.
func testOK(data any) contracts.Response {
	return &testResponse{
		status: http.StatusOK,
		body: testSuccessResponse[any]{
			Data:      data,
			Timestamp: time.Now().UTC(),
			Success:   true,
		},
	}
}
