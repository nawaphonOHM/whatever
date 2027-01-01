/* This is the text that must appear at the top of source files. */

package core_test

import (
	"bytes"
	"log/slog"
	"math"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nawaphonOHM/whatever/v3/internal/logging/core"
)

const (
	// The testFloatHuge exceeds the representable range for latency and response size.
	testFloatHuge = 1e20
	// The testFloatSizeFraction is a non-integral byte count that must remain in the payload.
	testFloatSizeFraction = 12.5
	// The testStatusFraction is an in-range but non-integral status input.
	testStatusFraction = 200.7
	// The testStatusLow is below the accepted HTTP status range.
	testStatusLow = 99
	// The testStatusHigh is above the accepted HTTP status range.
	testStatusHigh = 999
	// The testStatusMin is the lower inclusive HTTP status bound.
	testStatusMin = 100
	// The testStatusMax is the upper inclusive HTTP status bound.
	testStatusMax = 599
	// The testStatusWrapUint truncates to status 200 on 32-bit systems.
	testStatusWrapUint = uint64(1<<32 + testStatus200Num)
	// The testStatusWrapInt truncates to status 200 on 32-bit systems.
	testStatusWrapInt = int64(-1<<32 + testStatus200Num)
	// The testLatencyNeg5 exercises negative numeric and duration latency inputs.
	testLatencyNeg5 = -5
	// The testKeyRespSize identifies the response-size HTTP field and an input alias.
	testKeyRespSize = "responseSize"
	// The testKeyBytesOut is the alternate response-size input key.
	testKeyBytesOut = "bytes_out"
)

func TestGCPHandler_LatencyOverflow_PreservedInPayload(t *testing.T) {
	verifyPreservedAttr(t, testKeyLatencyMs, int64(math.MaxInt64), testKeyReqLatency)
	verifyPreservedAttr(t, testKeyLatency, uint64(math.MaxUint64), testKeyReqLatency)
	verifyPreservedAttr(t, testKeyLatency, testFloatHuge, testKeyReqLatency)
	verifyPreservedAttr(t, testKeyLatency, testLatencyNeg5*time.Millisecond, testKeyReqLatency)
	verifyPreservedAttr(t, testKeyLatency, "-5ms", testKeyReqLatency)
	verifyPreservedAttr(t, testKeyLatency, "NaN", testKeyReqLatency)
	verifyPreservedAttr(t, testKeyLatency, "fast", testKeyReqLatency)
	verifyPreservedAttr(t, testKeyLatency, testLatencyNeg5, testKeyReqLatency)
}

func TestGCPHandler_ResponseSizeOverflow_PreservedInPayload(t *testing.T) {
	verifyPreservedAttr(t, testKeyBytesOut, uint64(math.MaxUint64), testKeyRespSize)
	verifyPreservedAttr(t, testKeyBytesOut, testFloatHuge, testKeyRespSize)
	verifyPreservedAttr(t, testKeyBytesOut, testFloatSizeFraction, testKeyRespSize)
	verifyPreservedAttr(t, testKeyBytesOut, "-3", testKeyRespSize)
	verifyPreservedAttr(t, testKeyRespSize, -1, testKeyRespSize)
	verifyPreservedAttr(t, testKeyBytesOut, -1, testKeyRespSize)
}

func TestGCPHandler_StatusInvalid_PreservedInPayload(t *testing.T) {
	verifyPreservedAttr(t, testKeyStatusName, uint64(math.MaxUint64), testKeyStatusName)
	verifyPreservedAttr(t, testKeyStatusName, testStatusFraction, testKeyStatusName)
	verifyPreservedAttr(t, testKeyStatusName, testStatusLow, testKeyStatusName)
	verifyPreservedAttr(t, testKeyStatusName, testStatusHigh, testKeyStatusName)
}

func TestGCPHandler_StatusIntegerBoundaries(t *testing.T) {
	tests := []struct {
		value     any
		name      string
		status    float64
		extracted bool
	}{
		{name: "below minimum", value: uint64(testStatusMin - 1)},
		{name: "minimum", value: uint64(testStatusMin), extracted: true, status: testStatusMin},
		{name: "maximum", value: uint64(testStatusMax), extracted: true, status: testStatusMax},
		{name: "above maximum", value: uint64(testStatusMax + 1)},
		{name: "maximum signed integer", value: uint64(math.MaxInt64)},
		{name: "above signed integer range", value: uint64(math.MaxInt64) + 1},
		{name: "maximum unsigned integer", value: uint64(math.MaxUint64)},
		{name: "unsigned wrap", value: testStatusWrapUint},
		{name: "signed negative wrap", value: testStatusWrapInt},
		{name: "signed positive wrap", value: int64(testStatusWrapUint)},
		{name: "signed minimum", value: int64(testStatusMin), extracted: true, status: testStatusMin},
		{name: "signed maximum", value: int64(testStatusMax), extracted: true, status: testStatusMax},
	}

	for index := range tests {
		test := &tests[index]
		t.Run(test.name, func(t *testing.T) {
			if test.extracted {
				verifyStatusLog(t, test.value, test.status)

				return
			}

			verifyPreservedAttr(t, testKeyStatusName, test.value, testKeyStatusName)
		})
	}
}

// verifyPreservedAttr checks that an invalid value remains in the payload rather than the HTTP field.
func verifyPreservedAttr(t *testing.T, key string, val any, targetKey string) {
	t.Helper()

	var buf bytes.Buffer

	logger := slog.New(core.NewGCPHandler(&buf, nil))
	logger.Info("HTTP Request", "method", "GET", "path", "/", key, val)

	entry := parseLogMapNumbers(t, buf.Bytes())
	require.NotNil(t, entry[key])
	matchPreservedValue(t, val, entry[key])

	httpReq, ok := entry[testKeyHTTPRequest].(map[string]any)
	assert.True(t, ok)
	assert.Empty(t, httpReq[targetKey])
}
