// This is the text that must appear at the top of source files.

package contracts_test

import (
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/nawaphonOHM/whatever/v3/internal/rest/contracts"
	"github.com/stretchr/testify/assert"
)

type (
	// StringerVal implements String using a value receiver.
	StringerVal struct{ text string }
	// StringerPtr implements String using a pointer receiver.
	StringerPtr struct{ text string }
	// PanicStringer exercises propagation of String panics.
	PanicStringer struct{}
)

// String returns the stored text.
func (s StringerVal) String() string { return s.text }

// String returns the stored text.
func (s *StringerPtr) String() string { return s.text }

// String always panics to exercise error propagation.
func (PanicStringer) String() string { panic("stringer exploded") }

// TestSafeStringer covers values, nil interfaces, typed nils, and panics.
// A panic in the underlying String method must propagate to the caller.
func TestSafeStringer(t *testing.T) {
	t.Run("valid struct value", func(t *testing.T) {
		str, ok := contracts.SafeStringer(StringerVal{text: "val"})
		assert.True(t, ok)
		assert.Equal(t, "val", str)
	})

	t.Run("valid pointer value", func(t *testing.T) {
		str, ok := contracts.SafeStringer(&StringerPtr{text: "ptr"})
		assert.True(t, ok)
		assert.Equal(t, "ptr", str)
	})

	t.Run("nil interface", func(t *testing.T) {
		str, ok := contracts.SafeStringer(nil)
		assert.False(t, ok)
		assert.Empty(t, str)
	})

	t.Run("typed nil pointer", func(t *testing.T) {
		var s *StringerPtr

		str, ok := contracts.SafeStringer(s)
		assert.False(t, ok)
		assert.Empty(t, str)
	})

	t.Run("panicking stringer propagates panic", func(t *testing.T) {
		assert.Panics(t, func() {
			_, _ = contracts.SafeStringer(PanicStringer{})
		})
	})
}

// TestSetHeader checks canonicalization and empty-key handling.
func TestSetHeader(t *testing.T) {
	t.Run("empty key is ignored", func(t *testing.T) {
		var h map[string]string

		contracts.SetHeader(&h, "", "val")
		assert.Nil(t, h)
	})

	t.Run("canonicalizes keys and overwrites deterministic", func(t *testing.T) {
		var headers map[string]string

		contracts.SetHeader(&headers, "x-custom-header", "v1")
		assert.Equal(t, "v1", headers["X-Custom-Header"])

		contracts.SetHeader(&headers, "X-CUSTOM-HEADER", "v2")
		assert.Len(t, headers, 1)
		assert.Equal(t, "v2", headers["X-Custom-Header"])
	})
}

// TestWriteHeaders checks safe handling of missing writers and header values.
func TestWriteHeaders(t *testing.T) {
	t.Run("nil context or writer", func(t *testing.T) {
		assert.NotPanics(t, func() {
			contracts.WriteHeaders(nil, map[string]string{"K": "V"})
			contracts.WriteHeaders(&gin.Context{}, map[string]string{"K": "V"})
		})
	})

	t.Run("empty headers", func(t *testing.T) {
		recorder := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(recorder)
		contracts.WriteHeaders(c, nil)
		contracts.WriteHeaders(c, make(map[string]string))
		assert.Empty(t, recorder.Header())
	})

	t.Run("valid and empty headers", func(t *testing.T) {
		recorder := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(recorder)
		headers := map[string]string{
			"X-Custom": "value",
			"X-Empty":  "",
			"":         "invalid-key",
		}
		contracts.WriteHeaders(c, headers)
		assert.Equal(t, "value", recorder.Header().Get("X-Custom"))
		assert.Empty(t, recorder.Header().Get("X-Empty"))
		assert.Contains(t, recorder.Header(), "X-Empty")
		assert.NotContains(t, recorder.Header(), "")
	})
}
