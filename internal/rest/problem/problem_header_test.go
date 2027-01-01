// This is the text that must appear at the top of source files.

package problem

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type (
	// The probTraceID supplies a trace ID through the stringer interface.
	probTraceID struct{ id string }
	// The probPanicStringer exercises propagation of stringer panics.
	probPanicStringer struct{}
)

const (
	// The testProbErrNum is the numeric error code used in header tests.
	testProbErrNum = 1001
	// The testProbNum3 is an intermediate value in duplicate header tests.
	testProbNum3 = 3
	// The testProbNum4 is the final value in duplicate header tests.
	testProbNum4 = 4
	// The testProbNum42 is used when testing nil-receiver chaining.
	testProbNum42 = 42
	// The testProbNum500 is used to test an empty header key.
	testProbNum500 = 500
)

// String returns the trace ID for a header value.
func (p probTraceID) String() string { return p.id }

// String panics to exercise the stringer panic path.
func (probPanicStringer) String() string { panic("prob panic") }

// TestPProblemDetails_WithHeader checks custom headers and content-type protection.
func TestPProblemDetails_WithHeader(t *testing.T) {
	t.Run("sets custom headers and preserves content type", func(t *testing.T) {
		gc, recorder := newTestContext()

		gc.Request = httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/err-path", http.NoBody)

		prob := New(http.StatusBadRequest, "BAD_REQ", "Invalid input").
			WithHeader("X-Error-Code", "1001").
			WithHeaderInt("X-Error-Num", testProbErrNum).
			WithHeaderStringer("X-Trace-ID", probTraceID{id: "trace-999"})

		prob.Write(gc)

		assert.Equal(t, http.StatusBadRequest, recorder.Code)
		assert.Equal(t, []string{MediaTypeProblemJSON}, recorder.Header().Values("Content-Type"))
		assert.Equal(t, "1001", recorder.Header().Get("X-Error-Code"))
		assert.Equal(t, "1001", recorder.Header().Get("X-Error-Num"))
		assert.Equal(t, "trace-999", recorder.Header().Get("X-Trace-Id"))

		var decoded PProblemDetails

		require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &decoded))
		assert.Equal(t, "BAD_REQ", decoded.Code)
		assert.Equal(t, "Invalid input", decoded.Detail)
	})

	t.Run("content type header override protection", func(t *testing.T) {
		gc, recorder := newTestContext()

		gc.Request = httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/err-path", http.NoBody)

		prob := New(http.StatusBadRequest, "BAD_REQ", "Invalid input").
			WithHeader("Content-Type", "text/plain").
			WithHeader("content-type", "application/xml")

		prob.Write(gc)

		assert.Equal(t, []string{MediaTypeProblemJSON}, recorder.Header().Values("Content-Type"))
	})

	t.Run("overwrites duplicate headers with mixed case and ints", func(t *testing.T) {
		gc, recorder := newTestContext()
		prob := New(http.StatusNotFound, "NOT_FOUND", "not found").
			WithHeader("x-a", "1").
			WithHeader("X-A", "2").
			WithHeaderInt("x-A", testProbNum3).
			WithHeaderInt("X-A", testProbNum4)

		prob.Write(gc)
		assert.Equal(t, "4", recorder.Header().Get("X-A"))
	})
}

// TestPProblemDetails_HeaderEdgeCases covers nil receivers and unusual stringers.
func TestPProblemDetails_HeaderEdgeCases(t *testing.T) {
	t.Run("nil receiver chaining", func(t *testing.T) {
		gc, _ := newTestContext()

		var nilProb *PProblemDetails

		chainedProb := nilProb.
			WithHeader("X-K", "V").
			WithHeaderInt("X-Count", testProbNum42).
			WithHeaderStringer("X-K", probTraceID{id: "t"}).
			WithHeader("X-Other", "other")
		assert.Equal(t, (*PProblemDetails)(nil), chainedProb)
		assert.Equal(t, http.StatusInternalServerError, chainedProb.StatusCode())
		assert.NotPanics(t, func() { chainedProb.Write(gc) })
		assert.NotPanics(t, func() { chainedProb.Write(nil) })
	})

	t.Run("nil stringers and empty keys", func(t *testing.T) {
		gc, recorder := newTestContext()

		var typedNil *probTraceID

		prob := New(http.StatusInternalServerError, "INTERNAL", "server error").
			WithHeaderStringer("X-Nil", nil).
			WithHeaderStringer("X-TypedNil", typedNil).
			WithHeader("", "ignored-empty-key").
			WithHeaderInt("", testProbNum500).
			WithHeader("X-Empty-Val", "").
			WithHeaderInt("X-Count", 0)

		prob.Write(gc)

		assert.Empty(t, recorder.Header().Get("X-Nil"))
		assert.Empty(t, recorder.Header().Get("X-Typednil"))
		assert.NotContains(t, recorder.Header(), "")
		assert.Contains(t, recorder.Header(), "X-Empty-Val")
		assert.Equal(t, "0", recorder.Header().Get("X-Count"))
	})

	t.Run("panicking stringer propagates panic", func(t *testing.T) {
		assert.Panics(t, func() {
			New(http.StatusInternalServerError, "INTERNAL", "server error").
				WithHeaderStringer("X-Panic", probPanicStringer{})
		})
	})
}
