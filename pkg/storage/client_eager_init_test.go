// This is the text that must appear at the top of source files.

package storage_test

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"os"
	"os/exec"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nawaphonOHM/whatever/v3/pkg/storage"
)

const (
	// envStorageEagerHelper identifies the subprocess used for startup logging.
	envStorageEagerHelper = "TEST_PKG_STORAGE_GCP_EAGER"
	// msgStorageSlog identifies the emitted startup log entry.
	msgStorageSlog = "bare storage import startup slog"
)

func TestStorageEagerInitHelperProcess(t *testing.T) {
	if os.Getenv(envStorageEagerHelper) != "1" {
		t.Skip("not running as storage eager helper process")
	}

	_ = storage.DefaultConfig()

	slog.InfoContext(context.Background(), msgStorageSlog, "component", "storage_client")
}

func TestStorage_BareImportEagerGCPLogging(t *testing.T) {
	output := runStorageGCPEagerSubprocess(t)
	entry, ok := extractJSONLine(output)
	require.Truef(t, ok, "expected valid GCP JSON log entry in output:\n%s", output)
	assert.Equal(t, "INFO", entry["severity"])
	assert.Equal(t, msgStorageSlog, entry["message"])
	assert.Equal(t, "storage_client", entry["component"])
	assert.NotEmpty(t, entry["timestamp"])
}

func TestStorage_EagerSubprocessIgnoresArgvZero(t *testing.T) {
	original := os.Args[0]

	os.Args[0] = "nonexistent-storage-test-binary"
	defer func() { os.Args[0] = original }()

	output := runStorageGCPEagerSubprocess(t)
	assert.Contains(t, output, msgStorageSlog)
}

func TestStorage_ProductionDependenciesIncludeCore(t *testing.T) {
	cmd := exec.CommandContext(t.Context(), "go", "list", "-deps", "github.com/nawaphonOHM/whatever/v3/pkg/storage")
	out, err := cmd.Output()
	require.NoError(t, err)
	assert.Contains(t, string(out), "github.com/nawaphonOHM/whatever/v3/internal/logging/core")
}

// runStorageGCPEagerSubprocess starts a fresh process with GCP logging configured.
func runStorageGCPEagerSubprocess(t *testing.T) string {
	t.Helper()

	executable, err := os.Executable()
	require.NoError(t, err)

	cmd := exec.CommandContext(t.Context(), executable, "-test.run=^TestStorageEagerInitHelperProcess$", "-test.v")

	cmd.Env = append(os.Environ(),
		envStorageEagerHelper+"=1",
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

// isJSONLine identifies candidate log lines among the test runner output.
func isJSONLine(line string) bool {
	return strings.HasPrefix(line, "{") && strings.HasSuffix(line, "}")
}

// parseJSONCandidate decodes a candidate log line if it contains a JSON object.
func parseJSONCandidate(line string) (map[string]any, bool) {
	if !isJSONLine(line) {
		return nil, false
	}

	var entry map[string]any

	err := json.Unmarshal([]byte(line), &entry)
	if err != nil {
		return nil, false
	}

	return entry, true
}

// extractJSONLine finds the first JSON object emitted by the subprocess.
func extractJSONLine(output string) (map[string]any, bool) {
	for line := range strings.SplitSeq(output, "\n") {
		if entry, ok := parseJSONCandidate(strings.TrimSpace(line)); ok {
			return entry, true
		}
	}

	return nil, false
}
