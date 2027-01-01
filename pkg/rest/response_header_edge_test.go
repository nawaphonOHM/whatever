// This is the text that must appear at the top of source files.
// It can span multiple lines, as shown here.

package rest

import (
	"net/http"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

type (
	// dummyPointerStringer supplies a pointer-based header value.
	dummyPointerStringer struct{ val string }

	// dummyPanicStringer exercises propagation of String method panics.
	dummyPanicStringer struct{}
)

const (
	// testDefaultKey is the generic header used in chaining tests.
	testDefaultKey = "X-Key"
	// testPayloadData is the response body used by header edge tests.
	testPayloadData = "data"
	// testEdgeNum42 is the integer header value used in nil receiver tests.
	testEdgeNum42 = 42
	// testEdgeNum100 exercises an ignored integer header with an empty key.
	testEdgeNum100 = 100
	// testEdgeNumNeg exercises negative integer header values.
	testEdgeNumNeg = -50
	// testEdgeNum10 is the integer header value used with a nil context.
	testEdgeNum10 = 10
)

// String returns the pointer stringer's stored value.
func (p *dummyPointerStringer) String() string { return p.val }

// String panics to exercise the panicking stringer path.
func (dummyPanicStringer) String() string { panic("stringer panic") }

func TestResponseHeaders_NilReceivers(t *testing.T) {
	c, _ := newTestContext()
	testNilSuccessChaining(t, c)
	testNilNoContentChaining(t, c)
}

func TestResponseHeaders_StringerEdgeCases(t *testing.T) {
	t.Run("nil and typed nil stringer", func(t *testing.T) {
		c, w := newTestContext()

		var typedNil *dummyPointerStringer

		resp := OK(testPayloadData).
			WithHeaderStringer("X-Nil-Interface", nil).
			WithHeaderStringer("X-Typed-Nil", typedNil)

		resp.Write(c)

		assert.Empty(t, w.Header().Get("X-Nil-Interface"))
		assert.Empty(t, w.Header().Get("X-Typed-Nil"))
	})

	t.Run("panicking stringer propagates panic", func(t *testing.T) {
		assert.Panics(t, func() {
			OK(testPayloadData).WithHeaderStringer("X-Panicking", dummyPanicStringer{})
		})
	})
}

func TestResponseHeaders_EmptyKeysAndValues(t *testing.T) {
	c, w := newTestContext()
	resp := OK(testPayloadData).
		WithHeader("", "ignored").
		WithHeaderInt("", testEdgeNum100).
		WithHeaderStringer("", &dummyPointerStringer{val: "ignored"}).
		WithHeader("X-Empty-Value", "").
		WithHeaderInt("X-Zero", 0).
		WithHeaderInt("X-Negative", testEdgeNumNeg)

	resp.Write(c)
	assert.NotContains(t, w.Header(), "")
	assert.Empty(t, w.Header().Get("X-Empty-Value"))
	assert.Equal(t, "0", w.Header().Get("X-Zero"))
	assert.Equal(t, "-50", w.Header().Get("X-Negative"))

	assert.NotPanics(t, func() { resp.Write(nil) })
	assert.NotPanics(t, func() { NoContent().WithHeaderInt("X-K", testEdgeNum10).Write(nil) })
}

// testNilSuccessChaining checks chaining on a nil success response.
func testNilSuccessChaining(t *testing.T, c *gin.Context) {
	t.Helper()

	var nilSuccess *successResponse[string]

	chained := nilSuccess.
		WithHeader(testDefaultKey, "value").
		WithHeaderInt("X-Count", testEdgeNum42).
		WithHeaderStringer(testDefaultKey, &dummyPointerStringer{val: "v"}).
		WithHeader("X-Other", "other")
	assert.Nil(t, chained)
	assert.Equal(t, http.StatusOK, chained.StatusCode())
	assert.NotPanics(t, func() { chained.Write(c) })
	assert.NotPanics(t, func() { chained.Write(nil) })
}

// testNilNoContentChaining checks chaining on a nil no-content response.
func testNilNoContentChaining(t *testing.T, c *gin.Context) {
	t.Helper()

	var nilNoContent *noContentResponse

	chained := nilNoContent.
		WithHeader(testDefaultKey, "value").
		WithHeaderInt("X-Count", testEdgeNum42).
		WithHeaderStringer(testDefaultKey, &dummyPointerStringer{val: "v"}).
		WithHeader("X-Other", "other")
	assert.Nil(t, chained)
	assert.Equal(t, http.StatusNoContent, chained.StatusCode())
	assert.NotPanics(t, func() { chained.Write(c) })
	assert.NotPanics(t, func() { chained.Write(nil) })
}
