/* This is the text that must appear at the top of source files. */

package core_test

import (
	"bytes"
	"log/slog"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nawaphonOHM/whatever/v3/internal/logging/core"
)

type (
	// The stringValuer supplies a string through the [slog.LogValuer] interface.
	stringValuer struct{ val string }
	// The statusValuer supplies an integer status through the [slog.LogValuer] interface.
	statusValuer struct{ st int }
	// The latencyValuer supplies a duration through the [slog.LogValuer] interface.
	latencyValuer struct{ d time.Duration }
)

const (
	// The testRedactedStr is the resolved client IP string in the LogValuer fixture.
	testRedactedStr = "[REDACTED]"
	// The testStatus200Num is the valid status supplied by statusValuer.
	testStatus200Num = 200
	// The testLatencyFifteen is the duration supplied by latencyValuer.
	testLatencyFifteen = 15 * time.Millisecond
	// The testStatus99999 exercises a status above the accepted range.
	testStatus99999 = 99999
	// The testStatus1Num exercises a status below the accepted range.
	testStatus1Num = 1
	// The testStatusFractional exercises a non-integral status.
	testStatusFractional = 200.5
	// The testMethodInt42 is a non-string method value retained in the custom payload.
	testMethodInt42 = 42
	// The testKeyReqRemoteIP identifies the extracted client IP field.
	testKeyReqRemoteIP = "remoteIp"
	// The testKeyReqUserAgent identifies the extracted user-agent field.
	testKeyReqUserAgent = "userAgent"
)

// LogValue resolves the test string as a slog string value.
func (v stringValuer) LogValue() slog.Value { return slog.StringValue(v.val) }

// LogValue resolves the test status as a slog integer value.
func (v statusValuer) LogValue() slog.Value { return slog.IntValue(v.st) }

// LogValue resolves the test latency as a slog duration value.
func (v latencyValuer) LogValue() slog.Value { return slog.DurationValue(v.d) }

func TestGCPHandler_LogValuer_ResolvedBeforeConversion(t *testing.T) {
	var buf bytes.Buffer

	logger := slog.New(core.NewGCPHandler(&buf, nil))
	logger.Info("HTTP Request",
		testKeyMethodStr, testMethodGETStr,
		testKeyPathStr, "/",
		"client_ip", stringValuer{val: testRedactedStr},
		testKeyStatusStr, statusValuer{st: testStatus200Num},
		"latency", latencyValuer{d: testLatencyFifteen},
	)

	verifyLogValuerExtraction(t, buf.Bytes())
}

func TestGCPHandler_InvalidAndOutOfRangeStatus_PreservedInPayload(t *testing.T) {
	verifyInvalidStatusPreserved(t, testStatus99999)
	verifyInvalidStatusPreserved(t, testStatus1Num)
	verifyInvalidStatusPreserved(t, testStatusFractional)
	verifyInvalidStatusPreserved(t, "done")
}

func TestGCPHandler_NonStringMethodAndAgent_PreservedInPayload(t *testing.T) {
	var buf bytes.Buffer

	logger := slog.New(core.NewGCPHandler(&buf, nil))
	uaSlice := []string{"custom", "agent"}
	logger.Info("HTTP Request",
		testKeyPathStr, "/api",
		testKeyMethodStr, testMethodInt42,
		"user_agent", uaSlice,
	)
	verifyNonStringPayload(t, buf.Bytes())
}

// verifyLogValuerExtraction checks that resolved values populate the HTTP fields.
func verifyLogValuerExtraction(t *testing.T, data []byte) {
	t.Helper()

	entry := parseLogMap(t, data)
	httpReq, ok := entry[testKeyHTTPRequest].(map[string]any)
	require.True(t, ok)
	assert.Equal(t, testRedactedStr, httpReq[testKeyReqRemoteIP])
	assert.InDelta(t, float64(testStatus200Num), httpReq[testKeyStatusStr], 0)
	assert.Equal(t, "0.015s", httpReq[testKeyReqLatency])
}

// verifyStatusPayloadMatch accounts for JSON decoding integer values as float64.
func verifyStatusPayloadMatch(t *testing.T, expected, actual any) {
	t.Helper()

	if n, ok := expected.(int); ok {
		assert.InDelta(t, float64(n), actual, 0)

		return
	}

	assert.Equal(t, expected, actual)
}

// verifyInvalidStatusPreserved checks that an invalid status stays in the custom payload.
func verifyInvalidStatusPreserved(t *testing.T, rawStatus any) {
	t.Helper()

	var buf bytes.Buffer

	logger := slog.New(core.NewGCPHandler(&buf, nil))
	logger.Info("HTTP Request",
		testKeyMethodStr, testMethodGETStr,
		testKeyPathStr, "/",
		testKeyStatusStr, rawStatus,
	)

	entry := parseLogMap(t, buf.Bytes())
	verifyStatusPayloadMatch(t, rawStatus, entry[testKeyStatusStr])

	httpReq, ok := entry[testKeyHTTPRequest].(map[string]any)
	require.True(t, ok)
	assert.Empty(t, httpReq[testKeyStatusStr])
}

// verifyNonStringPayload checks that non-string method and agent values are not extracted.
func verifyNonStringPayload(t *testing.T, data []byte) {
	t.Helper()

	entry := parseLogMap(t, data)
	assert.InDelta(t, float64(testMethodInt42), entry[testKeyMethodStr], 0)
	assert.Equal(t, []any{"custom", "agent"}, entry["user_agent"])

	httpReq, ok := entry[testKeyHTTPRequest].(map[string]any)
	require.True(t, ok)
	assert.Empty(t, httpReq[testKeyReqMethod])
	assert.Empty(t, httpReq[testKeyReqUserAgent])
}
