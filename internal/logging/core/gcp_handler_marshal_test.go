/*
This is the text that must appear at the top of source files.
*/

package core_test

import (
	"bytes"
	"errors"
	"log/slog"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/nawaphonOHM/whatever/v3/internal/logging/core"
)

type (
	// invalidJSONMarshaler exercises handling of malformed JSON returned without an error.
	invalidJSONMarshaler struct{}
	// panickingJSONMarshaler exercises panic recovery for non-error values.
	panickingJSONMarshaler struct{}
	// failingJSONMarshaler exercises fallback after a marshaling error.
	failingJSONMarshaler struct{}
	// countingJSONMarshaler records how often a valid value is marshaled.
	countingJSONMarshaler struct{ calls *int }
)

// MarshalJSON returns an incomplete JSON object without reporting an error.
func (invalidJSONMarshaler) MarshalJSON() ([]byte, error) {
	return []byte("{"), nil
}

// MarshalJSON panics instead of returning a value.
func (panickingJSONMarshaler) MarshalJSON() ([]byte, error) {
	panic("JSON failed")
}

// MarshalJSON returns a marshaling error.
func (failingJSONMarshaler) MarshalJSON() ([]byte, error) {
	return nil, errors.New("custom marshal error")
}

// MarshalJSON increments the shared call count and returns a valid JSON object.
func (m countingJSONMarshaler) MarshalJSON() ([]byte, error) {
	*m.calls++
	return []byte(`{"ok":true}`), nil
}

func TestGCPHandler_NonErrorMarshalerFallbackPreservesSiblings(t *testing.T) {
	var buf bytes.Buffer

	logger := slog.New(core.NewGCPHandler(&buf, nil))
	logger.Info("broken marshaler", "invalid", invalidJSONMarshaler{}, "panic", panickingJSONMarshaler{},
		"fail", failingJSONMarshaler{}, serializeCountKey, serializeTestCount)

	entry := parseLogMap(t, buf.Bytes())
	expectedInvalid := "!ERROR:json: error calling MarshalJSON for type *core_test.invalidJSONMarshaler: " +
		"unexpected end of JSON input"
	assert.Equal(t, expectedInvalid, entry["invalid"])
	assert.Equal(t, "!PANIC: JSON failed", entry["panic"])

	expectedFail := "!ERROR:json: error calling MarshalJSON for type *core_test.failingJSONMarshaler: " +
		"custom marshal error"
	assert.Equal(t, expectedFail, entry["fail"])
	assertJSONNumber(t, serializeTestCount, entry[serializeCountKey])
}

func TestGCPHandler_ValidMarshalerCalledOnce(t *testing.T) {
	var buf bytes.Buffer

	calls := 0
	marshaler := countingJSONMarshaler{calls: &calls}
	logger := slog.New(core.NewGCPHandler(&buf, nil))
	logger.Info("valid marshaler", "custom", marshaler)

	entry := parseLogMap(t, buf.Bytes())
	assert.Equal(t, map[string]any{"ok": true}, entry["custom"])
	assert.Equal(t, 1, calls)
}
