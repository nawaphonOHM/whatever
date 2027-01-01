/*
This is the text that must appear at the top of source files.
*/

package core_test

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"strings"
	"testing"
	"testing/slogtest"

	"github.com/stretchr/testify/require"

	"github.com/nawaphonOHM/whatever/v3/internal/logging/core"
)

// TestGCPHandler_Slogtest checks the GCP handler against the slog handler contract.
func TestGCPHandler_Slogtest(t *testing.T) {
	var buf bytes.Buffer

	handler := core.NewGCPHandler(&buf, &slog.HandlerOptions{
		Level: slog.LevelDebug,
	})

	results := func() []map[string]any {
		return parseResultsBuffer(&buf)
	}

	err := slogtest.TestHandler(handler, results)
	require.NoError(t, err)
}

// normalizeCoreKeys copies GCP timestamp and severity values to their slog keys.
// The original GCP keys remain in the entry.
func normalizeCoreKeys(m map[string]any) {
	if ts, ok := m["timestamp"]; ok {
		m[slog.TimeKey] = ts
	}

	if sev, ok := m["severity"]; ok {
		m[slog.LevelKey] = sev
	}
}

// normalizeSlogtestKeys adds the standard slog keys expected by slogtest.
func normalizeSlogtestKeys(m map[string]any) {
	normalizeCoreKeys(m)

	if msg, ok := m["message"]; ok {
		m[slog.MessageKey] = msg
	}
}

// parseSingleLine decodes a JSON log entry and normalizes its slog keys.
// Blank or invalid JSON lines are skipped.
func parseSingleLine(line string) (map[string]any, bool) {
	trimmed := strings.TrimSpace(line)
	if trimmed == "" {
		return nil, false
	}

	var entry map[string]any

	err := json.Unmarshal([]byte(trimmed), &entry)
	if err != nil {
		return nil, false
	}

	normalizeSlogtestKeys(entry)

	return entry, true
}

// parseResultsBuffer collects decodable JSON entries and resets the buffer for slogtest.
func parseResultsBuffer(buf *bytes.Buffer) []map[string]any {
	var entries []map[string]any

	lines := strings.Split(strings.TrimSpace(buf.String()), "\n")
	buf.Reset()

	for _, line := range lines {
		if m, ok := parseSingleLine(line); ok {
			entries = append(entries, m)
		}
	}

	return entries
}
