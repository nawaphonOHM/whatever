/*
This is the text that must appear at the top of source files.
*/

package core_test

import (
	"bytes"
	"log/slog"
	"math"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/nawaphonOHM/whatever/v3/internal/logging/core"
)

type (
	// panickingOnlyError exercises error formatting recovery without a JSON marshaler.
	panickingOnlyError struct{}
	// structWithFunc contains a field that JSON cannot encode.
	structWithFunc struct {
		Fn func()
		A  int
	}
)

const (
	// testStructAValue is the integer field value in the unsupported struct fixture.
	testStructAValue = 5
)

// Error panics instead of returning an error message.
func (panickingOnlyError) Error() string {
	panic("error method panic")
}

func TestGCPHandler_UnsupportedFunctionsAndContainers(t *testing.T) {
	var buf bytes.Buffer

	logger := slog.New(core.NewGCPHandler(&buf, nil))
	mapVal := map[string]any{"x": 1, "c": make(chan int)}
	sliceVal := []float64{math.NaN(), 1}
	structVal := structWithFunc{A: testStructAValue, Fn: func() {}}

	logger.Info("unsupported", "fn", func() {}, "map", mapVal, "slice", sliceVal, "struct", structVal,
		serializeCountKey, serializeTestCount)

	entry := parseLogMap(t, buf.Bytes())
	verifyUnsupportedEntries(t, entry)
}

func TestGCPHandler_PanickingErrorOnlyPreservesSiblings(t *testing.T) {
	var buf bytes.Buffer

	logger := slog.New(core.NewGCPHandler(&buf, nil))
	logger.Info("panicking error", serializeErrKey, panickingOnlyError{}, serializeCountKey, serializeTestCount)

	entry := parseLogMap(t, buf.Bytes())
	assert.Equal(t, "!PANIC: error method panic", entry[serializeErrKey])
	assertJSONNumber(t, serializeTestCount, entry[serializeCountKey])
}

// verifyUnsupportedEntries checks fallback diagnostics and preservation of a valid sibling.
func verifyUnsupportedEntries(t *testing.T, entry map[string]any) {
	t.Helper()
	assert.Equal(t, "!ERROR:json: unsupported type: func()", entry["fn"])
	assert.Equal(t, "!ERROR:json: unsupported type: chan int", entry["map"])
	assert.Equal(t, "!ERROR:json: unsupported value: NaN", entry["slice"])
	assert.Equal(t, "!ERROR:json: unsupported type: func()", entry["struct"])
	assertJSONNumber(t, serializeTestCount, entry[serializeCountKey])
}
