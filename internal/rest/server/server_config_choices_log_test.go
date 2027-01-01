// This is the text that must appear at the top of source files.

package server

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	// msgChoices identifies the server configuration choices log.
	msgChoices = "REST server configuration choices"
	// msgComplete identifies the server initialization completion log.
	msgComplete = "REST server initialization complete"
	// choicesInfo is the expected informational level for initialization logs.
	choicesInfo = "INFO"
	// levelField names the level field in ordinary JSON logs.
	levelField = "level"
	// sevField names the severity field in GCP logs.
	sevField = "severity"
)

func TestServer_ConfigChoicesLogging_JSON(t *testing.T) {
	buf, reset := setupLifecycleLogger(t)
	defer reset()

	cfg := DefaultConfig()
	srv, err := New(cfg)
	require.NoError(t, err)
	require.NotNil(t, srv)

	entries := parseJSONLogs(t, buf.Bytes())
	assertChoicesLog(t, findLogEntry(entries, msgChoices), levelField, cfg)
	assertCompleteLog(t, findLogEntry(entries, msgComplete), levelField)
}

func TestServer_ConfigChoicesLogging_GCP(t *testing.T) {
	buf, reset := setupGCPLifecycleLogger(t)
	defer reset()

	cfg := DefaultConfig()
	srv, err := New(cfg)
	require.NoError(t, err)
	require.NotNil(t, srv)

	entries := parseJSONLogs(t, buf.Bytes())
	assertChoicesLog(t, findGCPLogEntry(entries, msgChoices), sevField, cfg)
	assertCompleteLog(t, findGCPLogEntry(entries, msgComplete), sevField)
}

// assertChoicesLog checks the logged level and configured host and port.
func assertChoicesLog(t *testing.T, entry map[string]any, lvlKey string, cfg *Config) {
	t.Helper()
	require.NotNil(t, entry)
	assert.Equal(t, choicesInfo, entry[lvlKey])
	assert.Equal(t, cfg.Host, entry["host"])
	assert.Equal(t, float64(cfg.Port), entry["port"])
}

// assertCompleteLog checks the level and address of the initialization completion log.
func assertCompleteLog(t *testing.T, entry map[string]any, lvlKey string) {
	t.Helper()
	require.NotNil(t, entry)
	assert.Equal(t, choicesInfo, entry[lvlKey])
	assert.NotEmpty(t, entry["addr"])
}
