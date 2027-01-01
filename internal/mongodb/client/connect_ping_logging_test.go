// This is the text that must appear at the top of source files.

package client

import (
	"bytes"
	"context"
	"io"
	"log/slog"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.mongodb.org/mongo-driver/v2/mongo"

	"github.com/nawaphonOHM/whatever/v3/internal/logging/core"
	"github.com/nawaphonOHM/whatever/v3/internal/mongodb/config"
)

type (
	clientLogMode struct {
		name     string
		levelKey string
		format   string
	}
)

const (
	clientLogFormatJSON = "json"
	clientLogFormatGCP  = "gcp"
)

func (m clientLogMode) handler(output io.Writer) slog.Handler {
	if m.format == clientLogFormatGCP {
		return core.NewGCPHandler(output, nil)
	}

	return slog.NewJSONHandler(output, nil)
}

// TestVerifyPingAndOptsLog_JSONAndGCP verifies ping and connection option logs in both formats.
func TestVerifyPingAndOptsLog_JSONAndGCP(t *testing.T) {
	modes := clientLogModes()
	for index := range modes {
		t.Run(modes[index].name, func(t *testing.T) { assertPingAndOptionsLog(t, modes[index]) })
	}
}

func clientLogModes() []clientLogMode {
	return []clientLogMode{
		{name: clientLogFormatJSON, levelKey: "level", format: clientLogFormatJSON},
		{name: clientLogFormatGCP, levelKey: "severity", format: clientLogFormatGCP},
	}
}

func assertPingAndOptionsLog(t *testing.T, mode clientLogMode) {
	t.Helper()

	var output bytes.Buffer

	setupWorkerLogger(t, mode.handler(&output))

	restore := SetMockPing(func(context.Context, *mongo.Client) error { return nil })
	t.Cleanup(restore)

	cfg := pingLoggingTestConfig()
	logConnectionOptions(t.Context(), cfg, true)
	require.NoError(t, verifyPing(t.Context(), cfg, nil))
	assertPingAndOptionsEntries(t, parseClientLogs(t, output.Bytes()), mode)
}

func pingLoggingTestConfig() *config.Config {
	cfg := config.DefaultConfig()

	cfg.Host = "127.0.0.1"
	cfg.AuthSource = "admin"

	return cfg
}

func assertPingAndOptionsEntries(t *testing.T, entries []map[string]any, mode clientLogMode) {
	t.Helper()
	assertOptionsEntry(t, findClientEntry(entries, msgResolveOpts), mode)
	assertPingEntry(t, findClientEntry(entries, msgPingSuccess), mode)
}

func assertOptionsEntry(t *testing.T, entry map[string]any, mode clientLogMode) {
	t.Helper()
	require.NotNil(t, entry)
	assert.Equal(t, logLevelInfo, entry[mode.levelKey])

	tls, ok := entry["tls"].(bool)
	if assert.True(t, ok) {
		assert.True(t, tls)
	}

	assert.Equal(t, "admin", entry["auth_source"])
}

func assertPingEntry(t *testing.T, entry map[string]any, mode clientLogMode) {
	t.Helper()
	require.NotNil(t, entry)
	assert.Equal(t, logLevelInfo, entry[mode.levelKey])
}
