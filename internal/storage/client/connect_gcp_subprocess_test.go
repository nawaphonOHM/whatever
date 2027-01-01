// This is the text that must appear at the top of source files.

package client

import (
	"bytes"
	"os"
	"os/exec"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestStorage_GCPSubprocess_Lifecycle verifies default logger initialization in isolation.
// Neither configured credential may be emitted in the subprocess output.
func TestStorage_GCPSubprocess_Lifecycle(t *testing.T) {
	output := runStorageGCPProcess(t, "TestStorageGCPLifecycleHelperProcess", envStorageGCPLifecycleHelper)
	assert.NotContains(t, output, gcpStorageTestConfig().AccessKeyID)
	assert.NotContains(t, output, gcpStorageTestConfig().SecretAccessKey)

	entries := extractStorageGCPJSONLines(t, output)
	require.NotEmpty(t, entries)
	assertStorageInitEntryGCP(t, findStorageLog(entries, msgStorageInit))
	assertStorageCompleteEntryGCP(t, findStorageLog(entries, msgStorageComplete))
}

// TestStorage_GCPSubprocess_Failure checks the structured failure record in isolation.
func TestStorage_GCPSubprocess_Failure(t *testing.T) {
	output := runStorageGCPProcess(t, "TestStorageGCPFailureHelperProcess", envStorageGCPFailureHelper)
	entries := extractStorageGCPJSONLines(t, output)
	require.NotEmpty(t, entries)

	failEntry := findStorageLog(entries, msgStorageFail)
	require.NotNil(t, failEntry)
	assertStorageGCPTimestamp(t, failEntry)
	assertStorageGCPSeverity(t, failEntry, "ERROR")
	assert.Equal(t, errSubprocessStorageFail, failEntry["error"])
	assert.Equal(t, "ExitAbnormal", failEntry["exit_flag"])
}

// runStorageGCPProcess runs a single helper in an isolated GCP logging environment.
// Both output streams are captured so unexpected text logs cannot be missed.
func runStorageGCPProcess(t *testing.T, helperName, envFlag string) string {
	t.Helper()

	executable, err := os.Executable()
	require.NoError(t, err)

	cmd := exec.CommandContext(t.Context(), executable, "-test.run=^"+helperName+"$", "-test.v")

	cmd.Env = []string{
		"PATH=" + os.Getenv("PATH"),
		"TMPDIR=" + os.Getenv("TMPDIR"),
		"HOME=" + os.Getenv("HOME"),
		envFlag + "=1",
		"OHM9996_CLOUD_PROVIDER=gcp",
		"OHM9996_OTEL_ENABLED=false",
		"OTEL_SDK_DISABLED=true",
		"OHM9996_LOGGING_OUTPUT=stdout",
		"OHM9996_LOGGING_LEVEL=info",
		"OHM9996_LOGGING_FORMAT=json",
	}

	var out bytes.Buffer

	cmd.Stdout = &out
	cmd.Stderr = &out
	require.NoError(t, cmd.Run())

	return out.String()
}

// extractStorageGCPJSONLines validates and collects non-framework subprocess output.
// Every application line must be GCP-compatible JSON with a valid timestamp.
func extractStorageGCPJSONLines(t *testing.T, output string) []map[string]any {
	t.Helper()

	var entries []map[string]any

	for line := range strings.SplitSeq(output, "\n") {
		if isGoTestFrameworkLine(line) {
			continue
		}

		trimmed := strings.TrimSpace(line)
		validateGCPLineFormat(t, trimmed)

		entries = append(entries, parseAndValidateStorageGCPJSONEntry(t, trimmed))
	}

	return entries
}
