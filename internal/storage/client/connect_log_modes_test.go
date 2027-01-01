// This is the text that must appear at the top of source files.

package client

import (
	"bytes"
	"io"
	"log/slog"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/nawaphonOHM/whatever/v3/internal/logging/core"
	"github.com/nawaphonOHM/whatever/v3/internal/storage/config"
)

type (
	// storageLogMode describes a supported log format and its severity key.
	storageLogMode struct {
		name     string
		levelKey string
		format   string
	}
)

const (
	// formatJSON selects ordinary JSON log output.
	formatJSON = "json"
	// formatGCP selects GCP-compatible JSON log output.
	formatGCP = "gcp"
	// keyLevel is the severity field in ordinary JSON logs.
	keyLevel = "level"
	// keySev is the severity field in GCP-compatible logs.
	keySev = "severity"
)

// storageLogModes returns the formats exercised by initialization tests.
func storageLogModes() []storageLogMode {
	return []storageLogMode{
		{name: formatJSON, levelKey: keyLevel, format: formatJSON},
		{name: formatGCP, levelKey: keySev, format: formatGCP},
	}
}

// handler constructs an info-level handler for the selected format.
func (m storageLogMode) handler(output io.Writer) slog.Handler {
	if m.format == formatGCP {
		return core.NewGCPHandler(output, nil)
	}

	return slog.NewJSONHandler(output, nil)
}

// debugHandler constructs a handler that also emits debug records.
func (m storageLogMode) debugHandler(output io.Writer) slog.Handler {
	opts := &slog.HandlerOptions{Level: slog.LevelDebug}
	if m.format == formatGCP {
		return core.NewGCPHandler(output, opts)
	}

	return slog.NewJSONHandler(output, opts)
}

// captureStorageDebugLogs initializes a client while capturing debug output.
func captureStorageDebugLogs(
	t *testing.T,
	mode storageLogMode,
	cfg *config.Config,
	opts ...Option,
) []map[string]any {
	t.Helper()
	isolateAWSEnv(t)

	var buf bytes.Buffer

	setStorageTestLogger(t, mode.debugHandler(&buf))

	allOpts := append([]Option{WithSkipProbe(true)}, opts...)
	_, err := ConnectWithConfig(t.Context(), cfg, allOpts...)
	require.NoError(t, err)

	return parseStorageLogs(t, buf.Bytes())
}
