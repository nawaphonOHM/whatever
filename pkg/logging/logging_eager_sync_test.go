/*
This is the text that must appear at the top of source files.
*/

package logging_test

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"os"
	"os/exec"
	"strings"
	"testing"

	"github.com/nawaphonOHM/whatever/v3/pkg/logging"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	// Selects the eager startup subprocess.
	envPkgEagerHelper = "TEST_PKG_LOGGING_GCP_EAGER"
	// Identifies the package logger startup entry.
	msgPkgLogging = "pkg logging eager startup"
	// Identifies the standard logger startup entry.
	msgPkgSlog = "pkg slog eager startup"
	// The structured module attribute key.
	keyModule = "module"
)

func TestLoggingGCPEagerHelperProcess(t *testing.T) {
	if os.Getenv(envPkgEagerHelper) != "1" {
		t.Skip("not running as pkg eager helper process")
	}

	logging.Info(msgPkgLogging, keyModule, "pkg_logging")
	slog.Info(msgPkgSlog, keyModule, "pkg_slog")
	logging.Flush()
}

func TestLogging_GCPEagerInit(t *testing.T) {
	output := runPkgGCPEagerSubprocess(t)
	lines := extractJSONLogLines(output)
	verifyPkgEntries(t, lines)
}

// runPkgGCPEagerSubprocess captures a fresh process's eager GCP startup logs.
func runPkgGCPEagerSubprocess(t *testing.T) string {
	t.Helper()

	executable, err := os.Executable()
	require.NoError(t, err)

	cmd := exec.CommandContext(t.Context(), executable, "-test.run=^TestLoggingGCPEagerHelperProcess$", "-test.v")

	cmd.Env = append(os.Environ(),
		envPkgEagerHelper+"=1",
		"OHM9996_CLOUD_PROVIDER=gcp",
		"OHM9996_LOGGING_OUTPUT=stdout",
		"OHM9996_LOGGING_LEVEL=info",
	)

	var out bytes.Buffer

	cmd.Stdout = &out
	cmd.Stderr = &out
	require.NoError(t, cmd.Run())

	return out.String()
}

// isJSONString reports whether a line has JSON object delimiters.
func isJSONString(s string) bool {
	return strings.HasPrefix(s, "{") && strings.HasSuffix(s, "}")
}

// extractJSONLogLines filters JSON objects from the subprocess output.
func extractJSONLogLines(output string) []string {
	var jsonLines []string

	for line := range strings.SplitSeq(output, "\n") {
		trimmed := strings.TrimSpace(line)
		if isJSONString(trimmed) {
			jsonLines = append(jsonLines, trimmed)
		}
	}

	return jsonLines
}

// parseEntries decodes and checks the severity of GCP log entries.
func parseEntries(t *testing.T, jsonLines []string) []map[string]any {
	t.Helper()

	entries := make([]map[string]any, 0, len(jsonLines))
	for _, line := range jsonLines {
		var entry map[string]any

		require.NoError(t, json.Unmarshal([]byte(line), &entry))
		assert.Equal(t, "INFO", entry["severity"])

		entries = append(entries, entry)
	}

	return entries
}

// checkEntryMatch compares a GCP entry's message and module.
func checkEntryMatch(entry map[string]any, expMsg, expMod string) bool {
	return entry["message"] == expMsg && entry[keyModule] == expMod
}

// findMatchingEntry finds a GCP entry with the requested message and module.
func findMatchingEntry(entries []map[string]any, expMsg, expMod string) bool {
	for _, entry := range entries {
		if checkEntryMatch(entry, expMsg, expMod) {
			return true
		}
	}

	return false
}

// verifyPkgEntries checks both package and standard logger startup entries.
func verifyPkgEntries(t *testing.T, jsonLines []string) {
	t.Helper()
	require.Len(t, jsonLines, 2)

	entries := parseEntries(t, jsonLines)

	assert.True(t, findMatchingEntry(entries, msgPkgLogging, "pkg_logging"))
	assert.True(t, findMatchingEntry(entries, msgPkgSlog, "pkg_slog"))
}
