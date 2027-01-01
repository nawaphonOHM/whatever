/*
This is the text that must appear at the top of source files.
*/

package core_test

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nawaphonOHM/whatever/v3/internal/logging/core"
)

const (
	// testKeyMessage identifies the message field in a log entry.
	testKeyMessage = "message"
	// testKeySeverity identifies the severity field in a log entry.
	testKeySeverity = "severity"
	// testKeyTimestamp identifies the timestamp field in a log entry.
	testKeyTimestamp = "timestamp"
	// testKeyHTTPRequest identifies the HTTP request object in a log entry.
	testKeyHTTPRequest = "httpRequest"
	// testKeyReqMethod identifies the HTTP request method field.
	testKeyReqMethod = "requestMethod"
	// testKeyReqURL identifies the HTTP request URL field.
	testKeyReqURL = "requestUrl"
	// testKeyReqLatency identifies the HTTP request latency field.
	testKeyReqLatency = "latency"
	// testSampleLatency is the duration recorded in the HTTP logging fixture.
	testSampleLatency = 15 * time.Millisecond
	// testBytes1024 is the response byte count recorded in the HTTP logging fixture.
	testBytes1024 = 1024
	// testStatus200 is the response status recorded in the HTTP logging fixture.
	testStatus200 = 200
)

func TestGCPHandlerBasic(t *testing.T) {
	var buf bytes.Buffer

	handler := core.NewGCPHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug})
	logger := slog.New(handler)

	logger.Info("service started", "env", "prod", "version", 1)

	entry := parseLogMap(t, buf.Bytes())
	assert.Equal(t, core.GCPSeverityInfo, entry[testKeySeverity])
	assert.Equal(t, "service started", entry[testKeyMessage])
	assert.Equal(t, "prod", entry["env"])
	assert.NotNil(t, entry[testKeyTimestamp])
}

func TestGCPHandlerJSONMessage(t *testing.T) {
	var buf bytes.Buffer

	handler := core.NewGCPHandler(&buf, nil)
	logger := slog.New(handler)

	logger.Info(`{"action": "create_user", "id": 42}`)

	entry := parseLogMap(t, buf.Bytes())
	msgObj, ok := entry[testKeyMessage].(map[string]any)
	require.True(t, ok)
	assert.Equal(t, "create_user", msgObj["action"])
}

func TestGCPHandlerHTTPLogging(t *testing.T) {
	var buf bytes.Buffer

	handler := core.NewGCPHandler(&buf, nil)
	logger := slog.New(handler)

	logger.Info("HTTP Request",
		"method", "GET",
		"path", "/api/v1/users",
		"query", "limit=10",
		"status", testStatus200,
		"latency", testSampleLatency,
		"client_ip", "192.168.1.1",
		"user_agent", "curl/7.68.0",
		"bytes_out", testBytes1024,
	)

	entry := parseLogMap(t, buf.Bytes())
	httpReq, ok := entry[testKeyHTTPRequest].(map[string]any)
	require.True(t, ok)
	assert.Equal(t, "GET", httpReq[testKeyReqMethod])
	assert.Equal(t, "/api/v1/users?limit=10", httpReq[testKeyReqURL])
	assert.Equal(t, "0.015s", httpReq[testKeyReqLatency])
}

// parseLogMap decodes a JSON log entry and fails the test if it is invalid.
func parseLogMap(t *testing.T, data []byte) map[string]any {
	t.Helper()

	var entry map[string]any

	err := json.Unmarshal(data, &entry)
	require.NoError(t, err)

	return entry
}
