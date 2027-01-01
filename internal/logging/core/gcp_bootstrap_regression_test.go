/*
This is the text that must appear at the top of source files.
*/

package core_test

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nawaphonOHM/whatever/v3/internal/logging/core"
)

const (
	// envBootstrapHelper marks the bootstrap helper subprocess.
	envBootstrapHelper = "TEST_GCP_BOOTSTRAP_HELPER"
	// testBootstrapMsg identifies the bootstrap log entry.
	testBootstrapMsg = "bootstrap test message"
)

func TestGCPBootstrapHelperProcess(t *testing.T) {
	if os.Getenv(envBootstrapHelper) != "1" {
		t.Skip("not running as helper process")
	}

	core.ResetDefault()
	core.Info(testBootstrapMsg)
	core.Flush()
}

func TestGCPBootstrap_NoPlainTextPreInitLines(t *testing.T) {
	output := runGCPBootstrapSubprocess(t)
	assertNoPlainTextLogLeaks(t, output)

	jsonLines := filterLogJSONLines(output)
	require.NotEmptyf(t, jsonLines, "expected at least one JSON log line")
	assert.Contains(t, jsonLines[len(jsonLines)-1], testBootstrapMsg)
}

// runGCPBootstrapSubprocess captures bootstrap output from a fresh process.
func runGCPBootstrapSubprocess(t *testing.T) string {
	t.Helper()

	cmd := exec.Command(os.Args[0], "-test.run=^TestGCPBootstrapHelperProcess$", "-test.v")

	cmd.Env = append(os.Environ(),
		envBootstrapHelper+"=1",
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

// isJSONLine checks for JSON object boundaries on a log line.
func isJSONLine(s string) bool {
	return strings.HasPrefix(s, "{") && strings.HasSuffix(s, "}")
}

// filterLogJSONLines selects object-shaped lines from subprocess output.
func filterLogJSONLines(output string) []string {
	var jsonLines []string

	for line := range strings.SplitSeq(output, "\n") {
		trimmed := strings.TrimSpace(line)
		if isJSONLine(trimmed) {
			jsonLines = append(jsonLines, trimmed)
		}
	}

	return jsonLines
}

// assertSingleGCPLine checks a line for valid GCP JSON and leaked plain text.
func assertSingleGCPLine(t *testing.T, trimmed string) {
	t.Helper()

	var entry map[string]any

	require.NoErrorf(t, json.Unmarshal([]byte(trimmed), &entry), "must be JSON: %s", trimmed)
	assert.NotEmptyf(t, entry["severity"], "every GCP log must have severity: %s", trimmed)
	assert.NotContains(t, trimmed, "INFO loading REST configuration")
}

// checkLineForLeaks checks non-harness output for plain text log leaks.
func checkLineForLeaks(t *testing.T, line string) {
	t.Helper()

	trimmed := strings.TrimSpace(line)
	if isTestHarnessLine(trimmed) {
		return
	}

	assertSingleGCPLine(t, trimmed)
}

// assertNoPlainTextLogLeaks checks every line of subprocess output.
func assertNoPlainTextLogLeaks(t *testing.T, output string) {
	t.Helper()

	for line := range strings.SplitSeq(output, "\n") {
		checkLineForLeaks(t, line)
	}
}
