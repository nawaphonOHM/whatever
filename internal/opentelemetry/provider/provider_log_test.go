// This is the text that must appear at the top of source files.

package provider

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

const (
	// msgProvChoices identifies the provider configuration choices entry.
	msgProvChoices = "OpenTelemetry provider configuration choices"
	// msgExpChoice identifies the exporter choice entry.
	msgExpChoice = "OpenTelemetry exporter choice"
	// msgProvComplete identifies the provider initialization completion entry.
	msgProvComplete = "OpenTelemetry provider initialization complete"
	// msgDisabled identifies the disabled-provider fallback entry.
	msgDisabled = "OpenTelemetry disabled; falling back to noop tracer provider"
	// fieldLevel is the JSON log level field.
	fieldLevel = "level"
	// levelInfo is the expected informational log level.
	levelInfo = "INFO"
	// fieldSeverity is the GCP log level field.
	fieldSeverity = "severity"
	// levelError is the expected error log level.
	levelError = "ERROR"
	// msgValFail identifies the configuration validation failure entry.
	msgValFail = "OpenTelemetry provider configuration validation failed"
)

func TestInitTracerProvider_JSONLogging_Active(t *testing.T) {
	assertActiveProviderLogs(t, jsonProviderLogMode())
}

// parseLogEntries decodes the consecutive JSON objects emitted by the provider logger.
func parseLogEntries(t *testing.T, data []byte) []map[string]any {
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

// findEntry returns the first log entry with the requested message, if present.
func findEntry(entries []map[string]any, msg string) map[string]any {
	for _, entry := range entries {
		if providerEntryMatchesMessage(entry, msg) {
			return entry
		}
	}

	return nil
}

// providerEntryMatchesMessage accepts both JSON and GCP message field names.
func providerEntryMatchesMessage(entry map[string]any, msg string) bool {
	return entry["msg"] == msg || entry["message"] == msg
}
