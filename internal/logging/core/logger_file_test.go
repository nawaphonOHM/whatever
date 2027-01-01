/*
This is the text that must appear at the top of source files.
*/

package core

import (
	"bytes"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/nawaphonOHM/whatever/v3/internal/logging/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestArgsToAttrs(t *testing.T) {
	const (
		key   = "user_id"
		value = "billing"
		pair  = "user_id=billing"
	)

	attr := slog.String(key, value)
	cases := []*struct {
		name string
		args []any
		want []string
	}{
		{name: "empty"},
		{name: "standalone", args: []any{attr}, want: []string{pair}},
		{name: "string pair", args: []any{key, value}, want: []string{pair}},
		{name: "unmatched string", args: []any{key}, want: []string{"!BADKEY=user_id"}},
		{name: "generic pair", args: []any{true, value}, want: []string{"true=billing"}},
		{name: "unmatched generic", args: []any{true}, want: []string{"!EXTRA=true"}},
		{name: "mixed", args: []any{attr, key, value, true}, want: []string{pair, pair, "!EXTRA=true"}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			attrs := argsToAttrs(tc.args)

			var got []string

			for i := range attrs {
				got = append(got, attrs[i].String())
			}

			assert.Equal(t, tc.want, got)
		})
	}
}

func TestLogger_LogAndLogAttrs(t *testing.T) {
	buf := &bytes.Buffer{}
	l := NewJSON(buf, config.LevelDebug)

	l.Log(t.Context(), config.SlogLevelInfo, "log message", "k1", "v1")
	l.LogAttrs(t.Context(), config.SlogLevelWarn, "log attrs message", slog.String("k2", "v2"))

	lines := strings.Split(strings.TrimSpace(buf.String()), testNewline)
	require.Len(t, lines, 2)
	verifyParsedLogPair(t, lines[0], lines[1])
}

func TestLogger_FileOutputAndClose(t *testing.T) {
	dir := t.TempDir()
	logPath := filepath.Join(dir, "app.log")
	cfg := &config.Config{Output: logPath, Level: "info", Format: "text"}

	l, err := NewFromConfig(cfg)
	require.NoError(t, err)
	require.NotNil(t, l)

	l.Info("file message 1")
	require.NoError(t, l.Close())

	content := readTestLogFile(t, dir)
	assert.Contains(t, string(content), "msg=\"file message 1\"")
}

func TestGlobal_LogAndLogAttrs(t *testing.T) {
	buf := &bytes.Buffer{}
	cleanup := CaptureLogs(buf, config.LevelDebug)

	defer cleanup()

	Log(t.Context(), config.SlogLevelInfo, "pkg log msg", "foo", "bar")
	LogAttrs(t.Context(), config.SlogLevelWarn, "pkg log attrs msg", slog.String("cat", "dog"))

	lines := strings.Split(strings.TrimSpace(buf.String()), testNewline)
	require.Len(t, lines, 2)
	verifyGlobalParsedLogs(t, lines[0], lines[1])
}

// readTestLogFile reads app.log within dir and closes the directory root during test cleanup.
func readTestLogFile(t *testing.T, dir string) []byte {
	t.Helper()

	root, err := os.OpenRoot(dir)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, root.Close()) })

	content, err := root.ReadFile("app.log")
	require.NoError(t, err)

	return content
}

// verifyParsedLogPair checks the messages, attributes, and levels emitted by Log and LogAttrs.
func verifyParsedLogPair(t *testing.T, line1, line2 string) {
	t.Helper()

	log1 := parseJSONLog(t, []byte(line1))
	assert.Equal(t, "log message", log1[testMsg])
	assert.Equal(t, "v1", log1["k1"])
	assert.Equal(t, "INFO", log1[testKeyLevel])

	log2 := parseJSONLog(t, []byte(line2))
	assert.Equal(t, "log attrs message", log2[testMsg])
	assert.Equal(t, "v2", log2["k2"])
	assert.Equal(t, "WARN", log2[testKeyLevel])
}
