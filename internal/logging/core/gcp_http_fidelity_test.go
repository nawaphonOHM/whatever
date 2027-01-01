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

const (
	// The testLatencyPointOne is the explicit latency retained over a conflicting flat value.
	testLatencyPointOne = "0.1s"
	// The testLatencyPointZeroFive is the normalized latency expected after precedence is applied.
	testLatencyPointZeroFive = "0.05s"
	// The testLatencyFive is the conflicting flat duration retained in the custom payload.
	testLatencyFive = 5 * time.Millisecond
	// The testLatency15Num is the millisecond value superseded by a generic latency.
	testLatency15Num = 15
	// The testLatencyFifty is the generic duration that supersedes the millisecond value.
	testLatencyFifty = 50 * time.Millisecond
	// The testQueryA1 is the explicit group query used in the collision test.
	testQueryA1 = "a=1"
	// The testQueryB2 is the flat query used in the collision test.
	testQueryB2 = "b=2"
	// The testKeyQuery identifies both grouped and flat query fixtures.
	testKeyQuery = "query"
	// The testKeyLatency identifies the generic latency attribute in the fixtures.
	testKeyLatency = "latency"
	// The testKeyLatencyMs identifies the millisecond latency attribute in the fixtures.
	testKeyLatencyMs = "latency_ms"
)

func TestGCPHandler_ExplicitLatency_DoesNotOverwrite(t *testing.T) {
	var buf bytes.Buffer

	logger := slog.New(core.NewGCPHandler(&buf, nil))
	logger.Info("HTTP Request", testKeyHTTPRequest, core.HttpRequest{Latency: testLatencyPointOne},
		testKeyLatency, testLatencyFive)

	verifyExplicitLatencyPreserved(t, buf.Bytes())
}

func TestGCPHandler_LatencyMs_Then_Latency_NoLoss(t *testing.T) {
	var buf bytes.Buffer

	logger := slog.New(core.NewGCPHandler(&buf, nil))
	logger.Info("HTTP Request", testKeyMethodStr, testMethodGETStr,
		testKeyPathStr, "/",
		testKeyLatencyMs, testLatency15Num,
		testKeyLatency, testLatencyFifty)

	verifyLatencyMsOrdering(t, buf.Bytes())
}

func TestGCPHandler_MultipleExplicitGroups_Merged(t *testing.T) {
	var buf bytes.Buffer

	logger := slog.New(core.NewGCPHandler(&buf, nil))
	g1 := slog.Group(testKeyHTTPRequest, testKeyMethodStr, testMethodGETStr,
		"foo", "a")
	g2 := slog.Group(testKeyHTTPRequest, testKeyMethodStr, "POST",
		"bar", "b")
	logger.Info("job", g1,
		g2)

	verifyMultipleExplicitGroups(t, buf.Bytes())
}

func TestGCPHandler_ExplicitGroupLeftover_CollidingFlatKey(t *testing.T) {
	var buf bytes.Buffer

	logger := slog.New(core.NewGCPHandler(&buf, nil))
	logger.Info("job", slog.Group(testKeyHTTPRequest, testKeyQuery, testQueryA1),
		testKeyQuery, testQueryB2)

	verifyExplicitLeftoverVsFlat(t, buf.Bytes())
}

// verifyExplicitLatencyPreserved checks that the flat conflicting latency remains in the payload.
func verifyExplicitLatencyPreserved(t *testing.T, data []byte) {
	t.Helper()

	entry := parseLogMap(t, data)
	httpReq, ok := entry[testKeyHTTPRequest].(map[string]any)
	require.True(t, ok)
	assert.Equal(t, testLatencyPointOne, httpReq[testKeyReqLatency])
	assert.Equal(t, "5ms", entry[testKeyLatency])
}

// verifyLatencyMsOrdering checks that a later generic latency replaces the millisecond value.
func verifyLatencyMsOrdering(t *testing.T, data []byte) {
	t.Helper()

	entry := parseLogMap(t, data)
	httpReq, ok := entry[testKeyHTTPRequest].(map[string]any)
	require.True(t, ok)
	assert.Equal(t, testLatencyPointZeroFive, httpReq[testKeyReqLatency])
	assert.Nil(t, entry[testKeyLatency])
	assert.Nil(t, entry[testKeyLatencyMs])
}

// verifyMultipleExplicitGroups checks first-value precedence and merged custom group leftovers.
func verifyMultipleExplicitGroups(t *testing.T, data []byte) {
	t.Helper()

	entry := parseLogMap(t, data)
	httpReq, ok := entry[testKeyHTTPRequest].(map[string]any)
	require.True(t, ok)
	assert.Equal(t, testMethodGETStr, httpReq[testKeyReqMethod])

	customReq, ok := entry["custom_httpRequest"].(map[string]any)
	require.True(t, ok)
	assert.Equal(t, "a", customReq["foo"])
	assert.Equal(t, "b", customReq["bar"])
	assert.Equal(t, "POST", customReq[testKeyMethodStr])
}

// verifyExplicitLeftoverVsFlat checks that grouped and flat query values remain distinct.
func verifyExplicitLeftoverVsFlat(t *testing.T, data []byte) {
	t.Helper()

	entry := parseLogMap(t, data)
	assert.Equal(t, testQueryB2, entry[testKeyQuery])

	customReq, ok := entry["custom_httpRequest"].(map[string]any)
	require.True(t, ok)
	assert.Equal(t, testQueryA1, customReq[testKeyQuery])
}
