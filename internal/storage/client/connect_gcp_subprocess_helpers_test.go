// This is the text that must appear at the top of source files.

package client

import (
	"encoding/json"
	"errors"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	// envStorageGCPLifecycleHelper selects the lifecycle subprocess helper.
	envStorageGCPLifecycleHelper = "TEST_STORAGE_GCP_LIFECYCLE_HELPER"
	// envStorageGCPFailureHelper selects the failure subprocess helper.
	envStorageGCPFailureHelper = "TEST_STORAGE_GCP_FAILURE_HELPER"
	// errSubprocessStorageFail is the error text expected in the subprocess log.
	errSubprocessStorageFail = "storage subprocess network error"
)

var (
	// rePlainTextDatePrefix detects the standard library's text log prefix.
	rePlainTextDatePrefix = regexp.MustCompile(`^\d{4}/\d{2}/\d{2} \d{2}:\d{2}:\d{2}`)
	// reSlogTextPattern detects slog's text handler format.
	reSlogTextPattern = regexp.MustCompile(`(^|\s)level=(DEBUG|INFO|WARN|ERROR)`)
	// errStorageSubprocess is logged by the failure subprocess.
	errStorageSubprocess = errors.New(errSubprocessStorageFail)
)

// TestStorageGCPLifecycleHelperProcess emits lifecycle logs in the subprocess only.
func TestStorageGCPLifecycleHelperProcess(t *testing.T) {
	if os.Getenv(envStorageGCPLifecycleHelper) != "1" {
		t.Skip("not running as storage gcp lifecycle helper process")
	}

	_, err := ConnectWithConfig(t.Context(), gcpStorageTestConfig(), WithSkipProbe(true))
	require.NoError(t, err)
}

// TestStorageGCPFailureHelperProcess emits a failure log without exiting the subprocess.
func TestStorageGCPFailureHelperProcess(t *testing.T) {
	if os.Getenv(envStorageGCPFailureHelper) != "1" {
		t.Skip("not running as storage gcp failure helper process")
	}

	SetExitFunc(func(int) {})
	require.ErrorIs(t, handleConnectionError(t.Context(), errStorageSubprocess), errStorageSubprocess)
}

// hasFrameworkPrefix recognizes test runner status lines rather than application logs.
func hasFrameworkPrefix(trimmed string) bool {
	prefixes := []string{
		"=== RUN", "=== PAUSE", "=== CONT", "--- PASS:", "--- SKIP:", "--- FAIL:",
		"ok ", "FAIL ", "? ", "coverage:", "testing: warning: no tests to run",
	}

	for _, p := range prefixes {
		if strings.HasPrefix(trimmed, p) {
			return true
		}
	}

	return false
}

// isFrameworkLine recognizes exact and prefixed test runner output.
func isFrameworkLine(trimmed string) bool {
	if trimmed == "PASS" || trimmed == "FAIL" {
		return true
	}

	return hasFrameworkPrefix(trimmed)
}

// isGoTestFrameworkLine ignores blank lines and test runner output.
func isGoTestFrameworkLine(line string) bool {
	trimmed := strings.TrimSpace(line)
	if trimmed == "" {
		return true
	}

	return isFrameworkLine(trimmed)
}

// validateGCPLineFormat rejects text log formats before JSON parsing.
func validateGCPLineFormat(t *testing.T, line string) {
	t.Helper()

	require.Falsef(t, rePlainTextDatePrefix.MatchString(line), "plain-text date prefix detected in output: %s", line)
	require.Falsef(t, reSlogTextPattern.MatchString(line), "slog text handler format detected in output: %s", line)
}

// validateParsedStorageGCPSeverity checks the severity of a parsed subprocess log.
func validateParsedStorageGCPSeverity(t *testing.T, entry map[string]any) {
	t.Helper()

	sev, ok := entry[logFieldSeverity].(string)
	require.Truef(t, ok, "expected severity in log entry: %v", entry)
	assert.NotEqualf(t, "DEFAULT", sev, "GCP severity must not be DEFAULT: %v", entry)
	assert.Truef(t, validGCPSeverity(sev), "severity %q is not in valid GCP severity enum: %v", sev, entry)
}

// parseAndValidateStorageGCPJSONEntry decodes and validates one application log line.
func parseAndValidateStorageGCPJSONEntry(t *testing.T, line string) map[string]any {
	t.Helper()

	var entry map[string]any

	err := json.Unmarshal([]byte(line), &entry)
	require.NoErrorf(t, err, "non-framework line failed to parse as valid JSON: %q", line)
	assertStorageGCPTimestamp(t, entry)
	validateParsedStorageGCPSeverity(t, entry)

	return entry
}
