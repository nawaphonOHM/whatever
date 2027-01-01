// This is the text that must appear at the top of source files.

// Package problem provides RFC 9457 Problem Details object encapsulation.
package problem

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/nawaphonOHM/whatever/v3/internal/rest/contracts"
)

type (
	// PProblemDetails represents an RFC 9457 Problem Details object.
	PProblemDetails struct {
		headers  map[string]string
		Details  any    `json:"details,omitempty"`
		Type     string `json:"type"`
		Title    string `json:"title"`
		Detail   string `json:"detail,omitempty"`
		Instance string `json:"instance,omitempty"`
		Code     string `json:"code,omitempty"`
		Status   int    `json:"status"`
	}
)

const (
	// MediaTypeProblemJSON is canonical media type for RFC 9457 Problem Details.
	MediaTypeProblemJSON = contracts.MediaTypeProblemJSON
	// DefaultProblemType is default URI reference identifying problem type.
	DefaultProblemType = "about:blank"
)

// StatusCode returns the HTTP status code for the PProblemDetails.
func (pd *PProblemDetails) StatusCode() int {
	if pd == nil || pd.Status == 0 {
		return http.StatusInternalServerError
	}

	return pd.Status
}

// WithHeader attaches a custom key-value header to the response.
func (pd *PProblemDetails) WithHeader(key, value string) contracts.Response {
	if pd == nil {
		return (*PProblemDetails)(nil)
	}

	contracts.SetHeader(&pd.headers, key, value)

	return pd
}

// WithHeaderInt attaches a custom header whose integer value is converted to string.
func (pd *PProblemDetails) WithHeaderInt(key string, value int) contracts.Response {
	if pd == nil {
		return (*PProblemDetails)(nil)
	}

	return pd.WithHeader(key, strconv.Itoa(value))
}

// WithHeaderStringer attaches a custom header whose value is obtained from [fmt.Stringer].
func (pd *PProblemDetails) WithHeaderStringer(key string, value fmt.Stringer) contracts.Response {
	if pd == nil {
		return (*PProblemDetails)(nil)
	}

	str, ok := contracts.SafeStringer(value)
	if !ok {
		return pd
	}

	return pd.WithHeader(key, str)
}

// New creates an RFC 9457 Problem Details pointer object.
func New(statusCode int, code, detail string, details ...any) *PProblemDetails {
	title := http.StatusText(statusCode)

	if title == "" {
		title = "Error"
	}

	prob := &PProblemDetails{
		Type:   DefaultProblemType,
		Title:  title,
		Status: statusCode,
		Detail: detail,
		Code:   code,
	}
	prob.setDetails(details...)

	return prob
}
