// This is the text that must appear at the top of source files.

package contracts

import (
	"fmt"
	"net/http"
	"reflect"

	"github.com/gin-gonic/gin"
)

type (
	// Response represents any HTTP response that can write itself to a Gin
	// context.
	Response interface {
		// StatusCode returns the HTTP status code of the response.
		StatusCode() int
		// Write renders the response to the given Gin context.
		Write(*gin.Context)
		// WithHeader attaches a custom key-value header to the response.
		WithHeader(_, _ string) Response
		// WithHeaderInt attaches a custom header whose integer value is converted to string.
		WithHeaderInt(_ string, _ int) Response
		// WithHeaderStringer attaches a custom header whose value is obtained from [fmt.Stringer].
		WithHeaderStringer(_ string, _ fmt.Stringer) Response
	}
)

const (
	// MediaTypeProblemJSON is the canonical media type for RFC 9457 Problem Details.
	MediaTypeProblemJSON = "application/problem+json"
)

// SafeStringer converts a [fmt.Stringer] to string safely handling untyped nil
// and typed-nil pointers.
func SafeStringer(s fmt.Stringer) (string, bool) {
	if isNilStringer(s) {
		return "", false
	}

	return s.String(), true
}

// SetHeader attaches a canonicalized key-value header into the target headers map, allocating if necessary.
func SetHeader(headers *map[string]string, key, value string) {
	if key == "" {
		return
	}

	if *headers == nil {
		*headers = make(map[string]string)
	}

	(*headers)[http.CanonicalHeaderKey(key)] = value
}

// WriteHeaders writes the provided headers map to the gin.Context Writer header map.
func WriteHeaders(c *gin.Context, headers map[string]string) {
	if !canWriteHeaders(c, headers) {
		return
	}

	applyHeaders(c.Writer.Header(), headers)
}

// isNilStringer detects both nil interfaces and stringers with nil values.
func isNilStringer(s fmt.Stringer) bool {
	if s == nil {
		return true
	}

	return isNilKind(s)
}

// isNilKind reports whether a value has a nil-able kind and is nil.
func isNilKind(v any) bool {
	val := reflect.ValueOf(v)
	if !isNillableKind(val.Kind()) {
		return false
	}

	return val.IsNil()
}

// isNillableKind reports whether values of k can be checked for nil.
func isNillableKind(k reflect.Kind) bool {
	switch k {
	case reflect.Chan, reflect.Func, reflect.Interface,
		reflect.Map, reflect.Pointer, reflect.Slice, reflect.UnsafePointer:
		return true
	default:
		return false
	}
}

// canWriteHeaders checks that a writer and at least one header are available.
func canWriteHeaders(c *gin.Context, headers map[string]string) bool {
	if c == nil {
		return false
	}

	if c.Writer == nil {
		return false
	}

	return len(headers) > 0
}

// applyHeaders copies the provided headers to the response writer.
func applyHeaders(h http.Header, headers map[string]string) {
	for k, v := range headers {
		applyHeader(h, k, v)
	}
}

// applyHeader sets a header when its key is not empty.
func applyHeader(h http.Header, key, value string) {
	if key != "" {
		h.Set(key, value)
	}
}
