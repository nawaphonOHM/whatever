/*
This is the text that must appear at the top of source files.
*/

package core_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"log/slog"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nawaphonOHM/whatever/v3/internal/logging/core"
)

type (
	// nilPointerError tests serialization of a typed nil error pointer.
	nilPointerError struct{ message string }
	// failingMarshalError has a usable error message but fails JSON marshaling.
	failingMarshalError struct{}
	// panickingMarshalError exercises recovery when both error and marshaling methods panic.
	panickingMarshalError struct{}
)

const (
	// serializeTestCount is a numeric sibling of error values in serialization tests.
	serializeTestCount = 42
	// serializeTestPort is the port value in nested serialization fixtures.
	serializeTestPort = 8080
	// serializeErrKey identifies error values in serialization fixtures.
	serializeErrKey = "err"
	// serializeCountKey identifies the numeric sibling in serialization fixtures.
	serializeCountKey = "count"
)

// Error returns the message from a non-nil receiver.
func (e *nilPointerError) Error() string {
	return e.message
}

// Error supplies the fallback message when JSON marshaling fails.
func (failingMarshalError) Error() string {
	return "marshal failed"
}

// MarshalJSON returns an error to exercise the error-string fallback.
func (failingMarshalError) MarshalJSON() ([]byte, error) {
	return nil, errors.New("invalid JSON")
}

// Error panics to exercise panic recovery while formatting an error.
func (panickingMarshalError) Error() string {
	panic("error method failed")
}

// MarshalJSON panics rather than returning JSON.
func (panickingMarshalError) MarshalJSON() ([]byte, error) {
	panic("marshal method failed")
}

func TestGCPHandler_TypedNilErrorPreservesSiblings(t *testing.T) {
	var (
		buf    bytes.Buffer
		nilErr *nilPointerError
	)

	logger := slog.New(core.NewGCPHandler(&buf, nil))
	logger.Info("nil error", serializeErrKey, nilErr, serializeCountKey, serializeTestCount)

	entry := parseLogMap(t, buf.Bytes())
	assert.Nil(t, entry[serializeErrKey])
	assertJSONNumber(t, serializeTestCount, entry[serializeCountKey])
}

func TestGCPHandler_FailingMarshalerPreservesSiblings(t *testing.T) {
	var buf bytes.Buffer

	logger := slog.New(core.NewGCPHandler(&buf, nil))
	logger.Info("broken error", serializeErrKey, failingMarshalError{}, serializeCountKey, serializeTestCount,
		slog.Group("nested", "port", serializeTestPort, "valid", json.RawMessage(`{"ok":true}`)))

	entry := parseLogMap(t, buf.Bytes())
	assert.Equal(t, "marshal failed", entry[serializeErrKey])
	assertJSONNumber(t, serializeTestCount, entry[serializeCountKey])

	nested, ok := entry["nested"].(map[string]any)
	require.True(t, ok)
	assertJSONNumber(t, serializeTestPort, nested["port"])
	assert.Equal(t, map[string]any{"ok": true}, nested["valid"])
}

func TestGCPHandler_PanickingMethodsPreserveSiblings(t *testing.T) {
	var buf bytes.Buffer

	logger := slog.New(core.NewGCPHandler(&buf, nil))
	logger.Info("broken methods", serializeErrKey, panickingMarshalError{}, serializeCountKey, serializeTestCount)

	entry := parseLogMap(t, buf.Bytes())
	assert.Equal(t, "!PANIC: error method failed", entry[serializeErrKey])
	assertJSONNumber(t, serializeTestCount, entry[serializeCountKey])
}

// assertJSONNumber checks both the decoded JSON number type and its exact value.
func assertJSONNumber(t *testing.T, expected float64, actual any) {
	t.Helper()
	require.IsType(t, float64(0), actual)
	assert.InDelta(t, expected, actual, 0)
}
