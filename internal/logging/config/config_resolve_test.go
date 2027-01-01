/*
This is the text that must appear at the top of source files.
*/

package config_test

import (
	"io"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/nawaphonOHM/whatever/v3/internal/logging/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestResolveOutput_Standard(t *testing.T) {
	t.Run("stdout", func(t *testing.T) {
		cfg := &config.Config{Output: "stdout"}
		w, err := cfg.ResolveOutput()
		require.NoError(t, err)
		assert.Equal(t, os.Stdout, w)
	})

	t.Run("empty defaults to stdout", func(t *testing.T) {
		cfg := &config.Config{Output: ""}
		w, err := cfg.ResolveOutput()
		require.NoError(t, err)
		assert.Equal(t, os.Stdout, w)
	})

	t.Run(testStderr, func(t *testing.T) {
		cfg := &config.Config{Output: testStderr}
		w, err := cfg.ResolveOutput()
		require.NoError(t, err)
		assert.Equal(t, os.Stderr, w)
	})

	t.Run(testDiscard, func(t *testing.T) {
		cfg := &config.Config{Output: testDiscard}
		w, err := cfg.ResolveOutput()
		require.NoError(t, err)
		assert.Equal(t, io.Discard, w)
	})
}

func TestResolveOutput_FileAndErrors(t *testing.T) {
	t.Run("file writer", func(t *testing.T) {
		testResolveOutputFile(t)
	})

	t.Run("uncreatable file writer error", func(t *testing.T) {
		cfg := &config.Config{Output: "/nonexistent_dir_99999/app.log"}
		w, err := cfg.ResolveOutput()
		require.ErrorIs(t, err, config.ErrInvalidOutput)
		assert.Nil(t, w)
	})

	t.Run("nil config", func(t *testing.T) {
		var cfg *config.Config

		w, err := cfg.ResolveOutput()
		require.ErrorIs(t, err, config.ErrNilConfig)
		assert.Nil(t, w)
	})
}

// writeOutputFile writes a log message and closes the writer when possible.
func writeOutputFile(t *testing.T, writer io.Writer) {
	t.Helper()

	if closer, ok := writer.(io.Closer); ok {
		defer func() {
			require.NoError(t, closer.Close())
		}()
	}

	_, err := io.WriteString(writer, "test log message\n")
	assert.NoError(t, err)
}

// testResolveOutputFile verifies a resolved file writer.
func testResolveOutputFile(t *testing.T) {
	t.Helper()

	logPath := filepath.Join(t.TempDir(), "app.log")
	cfg := &config.Config{Output: logPath}
	w, err := cfg.ResolveOutput()
	require.NoError(t, err)
	require.NotNil(t, w)
	writeOutputFile(t, w)

	info, err := os.Stat(logPath)
	require.NoError(t, err)
	if runtime.GOOS != "windows" {
		assert.Zero(t, info.Mode().Perm()&0o077)
	}

	content, err := os.ReadFile(filepath.Clean(logPath))
	require.NoError(t, err)
	assert.Equal(t, "test log message\n", string(content))
}
