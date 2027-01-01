// This is the text that must appear at the top of source files.

package contracts_test

import (
	"net/http"
	"testing"

	"github.com/nawaphonOHM/whatever/v3/internal/rest/contracts"
	"github.com/stretchr/testify/assert"
)

type (
	// MethodCase pairs a method with its expected HTTP name.
	MethodCase struct {
		name   string
		method contracts.HTTPMethod
	}
)

const (
	// Out-of-range method used in string tests.
	testInvalidMethod999 = 999
	// Second out-of-range method.
	testInvalidMethod99 = 99
)

// TestHTTPMethodGetNameValid checks the name of each supported method.
func TestHTTPMethodGetNameValid(t *testing.T) {
	for _, tc := range validMethodCases() {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.name, tc.method.GetName())
		})
	}
}

// TestHTTPMethodGetNamePanic checks that unknown methods panic.
func TestHTTPMethodGetNamePanic(t *testing.T) {
	assert.PanicsWithValue(t, "unknown HTTP method: 999", func() {
		contracts.HTTPMethod(testInvalidMethod999).GetName()
	})
	assert.PanicsWithValue(t, "unknown HTTP method: -1", func() {
		contracts.HTTPMethod(-1).GetName()
	})
}

// TestHTTPMethodString checks supported and unknown method strings.
func TestHTTPMethodString(t *testing.T) {
	for _, tc := range validMethodCases() {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.name, tc.method.String())
		})
	}

	t.Run("unknown", func(t *testing.T) {
		assert.Equal(t, "UNKNOWN(999)", contracts.HTTPMethod(testInvalidMethod999).String())
	})
}

// TestHTTPMethodIsValid checks supported and out-of-range values.
func TestHTTPMethodIsValid(t *testing.T) {
	assert.True(t, contracts.GET.IsValid())
	assert.True(t, contracts.TRACE.IsValid())
	assert.False(t, contracts.HTTPMethod(-1).IsValid())
	assert.False(t, contracts.HTTPMethod(testInvalidMethod99).IsValid())
}

// validMethodCases lists the supported HTTP method names.
func validMethodCases() []*MethodCase {
	return []*MethodCase{
		{name: http.MethodGet, method: contracts.GET},
		{name: http.MethodHead, method: contracts.HEAD},
		{name: http.MethodPost, method: contracts.POST},
		{name: http.MethodPut, method: contracts.PUT},
		{name: http.MethodPatch, method: contracts.PATCH},
		{name: http.MethodDelete, method: contracts.DELETE},
		{name: http.MethodOptions, method: contracts.OPTIONS},
		{name: http.MethodConnect, method: contracts.CONNECT},
		{name: http.MethodTrace, method: contracts.TRACE},
	}
}
