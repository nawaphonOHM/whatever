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
	// The testHTTPStatus204Num is the replacement status observed after extraction.
	testHTTPStatus204Num = 204
	// The testRedactedVal is the replacement client IP observed after extraction.
	testRedactedVal = "[REDACTED]"
	// The testKeyMethodVal is an unchanged method in the redaction fixture.
	testKeyMethodVal = "GET"
	// The testPathAPI is an unchanged path in the redaction fixture.
	testPathAPI = "/api"
)

func TestGCPHandler_ReplaceAttrBeforeHTTPExtraction(t *testing.T) {
	var buf bytes.Buffer

	opts := &slog.HandlerOptions{
		ReplaceAttr: redactHTTPAttr,
	}
	logger := slog.New(core.NewGCPHandler(&buf, opts))
	logger.Info("HTTP Request",
		"method", testKeyMethodVal,
		"path", testPathAPI,
		testKeyStatusName, testHTTPStatus200Num,
		"client_ip", "1.2.3.4",
		"user_agent", "Mozilla/5.0",
	)

	verifyRedactedHTTPLog(t, buf.Bytes())
}

// redactStatusAttr replaces the status before HTTP extraction in the redaction test.
func redactStatusAttr(a slog.Attr) slog.Attr {
	if a.Key == testKeyStatusName {
		return slog.Int(a.Key, testHTTPStatus204Num)
	}

	return a
}

// redactAgentAttr removes the user agent and delegates status replacement.
func redactAgentAttr(a slog.Attr) slog.Attr {
	if a.Key == "user_agent" {
		return slog.Attr{}
	}

	return redactStatusAttr(a)
}

// redactTopAttr redacts the client IP and delegates the other test replacements.
func redactTopAttr(a slog.Attr) slog.Attr {
	if a.Key == "client_ip" {
		return slog.String(a.Key, testRedactedVal)
	}

	return redactAgentAttr(a)
}

// redactHTTPAttr applies the test replacements only to top-level attributes.
func redactHTTPAttr(groups []string, a slog.Attr) slog.Attr {
	if len(groups) > 0 {
		return a
	}

	return redactTopAttr(a)
}

// verifyRedactedHTTPLog checks that extraction observes replaced and removed attributes.
func verifyRedactedHTTPLog(t *testing.T, data []byte) {
	t.Helper()

	entry := parseLogMap(t, data)
	httpReq, ok := entry[testKeyHTTPRequest].(map[string]any)
	require.True(t, ok)
	assert.Equal(t, testRedactedVal, httpReq["remoteIp"])
	assert.Empty(t, httpReq["userAgent"])
	assert.InDelta(t, float64(testHTTPStatus204Num), httpReq["status"], 0)
	assert.Equal(t, testKeyMethodVal, httpReq[testKeyReqMethod])
	assert.Equal(t, testPathAPI, httpReq[testKeyReqURL])
}
