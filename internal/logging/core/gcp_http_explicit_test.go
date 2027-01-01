/* This is the text that must appear at the top of source files. */

package core_test

import (
	"bytes"
	"log/slog"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nawaphonOHM/whatever/v3/internal/logging/core"
)

const (
	// The testHTTPStatus200Num is the normalized numeric status expected from the explicit map.
	testHTTPStatus200Num = 200
	// The testMethodGET is the method extracted from the explicit HTTP fixtures.
	testMethodGET = "GET"
	// The testKeyMethod identifies the method in explicit group and map fixtures.
	testKeyMethod = "method"
	// The testKeyStatus identifies both valid and intentionally invalid explicit statuses.
	testKeyStatus = "status"
	// The testKeyFoo identifies a custom field that must survive explicit extraction.
	testKeyFoo = "foo"
)

func TestGCPHandler_ExplicitGroup_LeftoverPreserved(t *testing.T) {
	var buf bytes.Buffer

	logger := slog.New(core.NewGCPHandler(&buf, nil))
	group := slog.Group("httpRequest",
		testKeyMethod, testMethodGET,
		testKeyStatus, "done",
		testKeyFoo, "bar",
	)
	logger.Info("processed", group)

	verifyExplicitGroupLeftover(t, buf.Bytes())
}

func TestGCPHandler_ExplicitMap_LeftoverAndNormalization(t *testing.T) {
	var buf bytes.Buffer

	logger := slog.New(core.NewGCPHandler(&buf, nil))
	explicitMap := map[string]any{
		testKeyMethod: testMethodGET,
		"latency":     "15ms",
		testKeyStatus: "200",
		testKeyFoo:    1,
	}
	logger.Info("processed", "httpRequest", explicitMap)

	verifyExplicitMapLeftover(t, buf.Bytes())
}

func TestGCPHandler_ExplicitStruct_LatencyNormalization(t *testing.T) {
	var buf bytes.Buffer

	logger := slog.New(core.NewGCPHandler(&buf, nil))
	explicitReq := &core.HttpRequest{
		RequestMethod: testMethodGET,
		Latency:       "15ms",
	}
	logger.Info("processed", "httpRequest", explicitReq)

	entry := parseLogMap(t, buf.Bytes())
	httpReq, ok := entry[testKeyHTTPRequest].(map[string]any)
	require.True(t, ok)
	assert.Equal(t, "0.015s", httpReq[testKeyReqLatency])
}

// verifyExplicitGroupLeftover checks the extracted method and unconsumed group fields.
func verifyExplicitGroupLeftover(t *testing.T, data []byte) {
	t.Helper()

	entry := parseLogMap(t, data)
	httpReq, ok := entry[testKeyHTTPRequest].(map[string]any)
	require.True(t, ok)
	assert.Equal(t, testMethodGET, httpReq[testKeyReqMethod])

	customReq, ok := entry["custom_httpRequest"].(map[string]any)
	require.True(t, ok)
	assert.Equal(t, "done", customReq[testKeyStatus])
	assert.Equal(t, "bar", customReq[testKeyFoo])
}

// verifyExplicitMapLeftover checks normalized HTTP fields and the remaining custom map field.
func verifyExplicitMapLeftover(t *testing.T, data []byte) {
	t.Helper()

	entry := parseLogMap(t, data)
	httpReq, ok := entry[testKeyHTTPRequest].(map[string]any)
	require.True(t, ok)
	assert.Equal(t, testMethodGET, httpReq[testKeyReqMethod])
	assert.Equal(t, "0.015s", httpReq[testKeyReqLatency])
	assert.InDelta(t, float64(testHTTPStatus200Num), httpReq[testKeyStatus], 0)

	customReq, ok := entry["custom_httpRequest"].(map[string]any)
	require.True(t, ok)
	assert.InDelta(t, float64(1), customReq[testKeyFoo], 0)
}
