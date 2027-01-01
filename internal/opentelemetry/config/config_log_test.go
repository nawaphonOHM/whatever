// This is the text that must appear at the top of source files.

package config

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nawaphonOHM/whatever/v3/internal/logging/core"
)

const (
	// logMsgChoices identifies the configuration choices log entry.
	logMsgChoices = "OpenTelemetry configuration choices"
	// logMsgComplete identifies the configuration initialization completion entry.
	logMsgComplete = "OpenTelemetry configuration initialization complete"
	// fieldSeverity is the GCP log level field.
	fieldSeverity = "severity"
	// fieldLevel is the JSON log level field.
	fieldLevel = "level"
	// levelInfo is the expected informational log level.
	levelInfo = "INFO"
)

func TestLoad_JSONLogging(t *testing.T) {
	assertConfigLoadFormat(t, fieldLevel, captureJSONLoadLogs)
}

func TestLoad_GCPLogging(t *testing.T) {
	assertConfigLoadFormat(t, fieldSeverity, captureGCPLoadLogs)
}

// parseJSONLogs decodes the consecutive JSON objects emitted by the logger.
func parseJSONLogs(t *testing.T, data []byte) []map[string]any {
	t.Helper()

	var entries []map[string]any

	decoder := json.NewDecoder(bytes.NewReader(data))
	for decoder.More() {
		var entry map[string]any

		require.NoError(t, decoder.Decode(&entry))

		entries = append(entries, entry)
	}

	return entries
}

// findLogEntry returns the first entry with the requested message, if present.
func findLogEntry(entries []map[string]any, msg string) map[string]any {
	for _, entry := range entries {
		if logEntryMatchesMessage(entry, msg) {
			return entry
		}
	}

	return nil
}

// logEntryMatchesMessage accepts both JSON and GCP message field names.
func logEntryMatchesMessage(entry map[string]any, msg string) bool {
	return entry["msg"] == msg || entry["message"] == msg
}

// assertChoicesAttrs checks the configuration values recorded in the choices entry.
func assertChoicesAttrs(t *testing.T, entry map[string]any) {
	t.Helper()
	require.NotNil(t, entry)
	assert.Equal(t, DefaultEnabled, entry["enabled"])
	assert.Equal(t, DefaultServiceName, entry["service_name"])
	assert.Equal(t, DefaultEndpoint, entry["endpoint"])
	assert.Equal(t, DefaultProtocol, entry["protocol"])
	assert.Equal(t, DefaultInsecure, entry["insecure"])
	assert.Equal(t, DefaultSampleRate, entry["sample_rate"])
}

// captureJSONLoadLogs redirects JSON-formatted logs to output until reset.
func captureJSONLoadLogs(output *bytes.Buffer) func() {
	return core.CaptureLogs(output)
}

// captureGCPLoadLogs redirects GCP-formatted logs to output until reset.
func captureGCPLoadLogs(output *bytes.Buffer) func() {
	handler := core.NewGCPHandler(output, nil)
	return core.SetTestLogger(core.NewWithHandler(handler))
}

// assertConfigLoadFormat checks lifecycle entries and levels for a logging format.
func assertConfigLoadFormat(t *testing.T, levelKey string, capture func(*bytes.Buffer) func()) {
	t.Helper()

	entries := captureConfigLoadLogs(t, capture)
	choices := findLogEntry(entries, logMsgChoices)
	assertChoicesAttrs(t, choices)
	assertLogLevel(t, choices, levelKey)

	complete := findLogEntry(entries, logMsgComplete)
	assertLogLevel(t, complete, levelKey)
}

// captureConfigLoadLogs loads defaults and returns the resulting structured logs.
func captureConfigLoadLogs(t *testing.T, capture func(*bytes.Buffer) func()) []map[string]any {
	t.Helper()
	clearEnv(t)

	output := new(bytes.Buffer)
	reset := capture(output)

	defer reset()

	_, err := Load()
	require.NoError(t, err)

	return parseJSONLogs(t, output.Bytes())
}

// assertLogLevel checks that an entry records the expected informational level.
func assertLogLevel(t *testing.T, entry map[string]any, field string) {
	t.Helper()
	require.NotNil(t, entry)
	assert.Equal(t, levelInfo, entry[field])
}
