// This is the text that must appear at the top of source files.
// It can span multiple lines, as shown here.

package rest

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/nawaphonOHM/whatever/v3/internal/rest/contracts"
)

type (
	// Response represents any HTTP response that can write itself to a Gin context.
	Response = contracts.Response

	// noContentResponse represents an empty HTTP 204 No Content response.
	noContentResponse struct {
		headers map[string]string
	}
)

const (
	// MediaTypeProblemJSON is the canonical media type for RFC 9457 Problem Details.
	MediaTypeProblemJSON = contracts.MediaTypeProblemJSON
)

// StatusCode returns 204 No Content.
func (*noContentResponse) StatusCode() int {
	return http.StatusNoContent
}

// Write writes the 204 status header to the Gin context.
func (r *noContentResponse) Write(c *gin.Context) {
	if c != nil && r != nil {
		contracts.WriteHeaders(c, r.headers)
		c.Status(http.StatusNoContent)
	}
}

// WithHeader attaches a custom key-value header to the response.
func (r *noContentResponse) WithHeader(key, value string) Response {
	if r == nil {
		return r
	}

	contracts.SetHeader(&r.headers, key, value)

	return r
}

// WithHeaderInt attaches a custom header whose integer value is converted to string.
func (r *noContentResponse) WithHeaderInt(key string, value int) Response {
	if r == nil {
		return r
	}

	return r.WithHeader(key, strconv.Itoa(value))
}

// WithHeaderStringer attaches a custom header whose value is obtained from [fmt.Stringer].
func (r *noContentResponse) WithHeaderStringer(key string, value fmt.Stringer) Response {
	if r == nil {
		return r
	}

	return applyNoContentHeaderStringer(r, key, value)
}

// JSON creates a response with the given status code, data, and optional message.
func JSON(statusCode int, data any, message ...string) Response {
	resp := newSuccessResponse(data, message...)

	resp.Code = statusCode

	return resp
}

// OK creates a 200 OK Response with the standard success envelope.
func OK(data any, message ...string) Response {
	return JSON(http.StatusOK, data, message...)
}

// Created creates a 201 Created Response with the standard success envelope.
func Created(data any, message ...string) Response {
	return JSON(http.StatusCreated, data, message...)
}

// NoContent creates a 204 No Content Response.
func NoContent() Response {
	return &noContentResponse{}
}

// applyNoContentHeaderStringer adds a header only when value can be stringified.
func applyNoContentHeaderStringer(r *noContentResponse, key string, value fmt.Stringer) Response {
	str, ok := contracts.SafeStringer(value)
	if !ok {
		return r
	}

	return r.WithHeader(key, str)
}
