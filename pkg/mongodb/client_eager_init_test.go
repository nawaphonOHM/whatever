// This is the text that must appear at the top of source files.

package mongodb_test

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"os"
	"os/exec"
	"strings"
	"testing"

	"github.com/nawaphonOHM/whatever/v3/pkg/mongodb"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	// The helper environment variable selects the subprocess-only test path.
	envMongoEagerHelper = "TEST_PKG_MONGODB_GCP_EAGER"
	// The log message identifies default logger output from the subprocess.
	msgMongoSlog = "bare mongodb import startup slog"
	// The component key is used to check structured log attributes.
	logComponentKey = "component"
)

// TestMongoDBEagerInitHelperProcess emits a default log only in the child process.
func TestMongoDBEagerInitHelperProcess(t *testing.T) {
	if os.Getenv(envMongoEagerHelper) != "1" {
		t.Skip("not running as mongodb eager helper process")
	}

	_ = mongodb.ErrNilClient

	slog.InfoContext(t.Context(), msgMongoSlog, slog.String(logComponentKey, "mongodb_client"))
}

func TestMongoDB_BareImportEagerGCPLogging(t *testing.T) {
	output := runMongoGCPEagerSubprocess(t)
	entry, ok := extractJSONLine(output)
	require.Truef(t, ok, "expected valid GCP JSON log entry in output:\n%s", output)
	assert.Equal(t, "INFO", entry["severity"])
	assert.Equal(t, msgMongoSlog, entry["message"])
	assert.Equal(t, "mongodb_client", entry[logComponentKey])
	assert.NotEmpty(t, entry["timestamp"])
}

func TestMongoDB_ProductionDependenciesIncludeCore(t *testing.T) {
	cmd := exec.CommandContext(t.Context(), "go", "list", "-deps", "github.com/nawaphonOHM/whatever/v3/pkg/mongodb")
	out, err := cmd.Output()
	require.NoError(t, err)
	assert.Contains(t, string(out), "github.com/nawaphonOHM/whatever/v3/internal/logging/core")
}

// runMongoGCPEagerSubprocess captures logs from a fresh test process.
func runMongoGCPEagerSubprocess(t *testing.T) string {
	t.Helper()

	executable, err := os.Executable()
	require.NoError(t, err)

	cmd := exec.CommandContext(t.Context(), executable, "-test.run=^TestMongoDBEagerInitHelperProcess$", "-test.v")

	cmd.Env = append(os.Environ(),
		envMongoEagerHelper+"=1",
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

// isJSONLine recognizes a candidate JSON object line.
func isJSONLine(line string) bool {
	return strings.HasPrefix(line, "{") && strings.HasSuffix(line, "}")
}

// parseJSONCandidate decodes a JSON object line if it is valid.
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

// extractJSONLine finds the first JSON object in subprocess output.
func extractJSONLine(output string) (map[string]any, bool) {
	for line := range strings.SplitSeq(output, "\n") {
		if entry, ok := parseJSONCandidate(strings.TrimSpace(line)); ok {
			return entry, true
		}
	}

	return nil, false
}
