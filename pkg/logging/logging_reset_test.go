/*
This is the text that must appear at the top of source files.
*/

package logging_test

import (
	"bytes"
	"log"
	"log/slog"
	"os"
	"os/exec"
	"testing"

	"github.com/nawaphonOHM/whatever/v3/internal/logging/config"
	"github.com/nawaphonOHM/whatever/v3/internal/logging/core"
	"github.com/nawaphonOHM/whatever/v3/pkg/logging"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	// Selects the reset subprocess.
	envPkgResetHelper = "TEST_PKG_LOGGING_RESET_HELPER"
	// Identifies the package logger reset entry.
	msgResetLogging = "pkg logging reset message"
	// Identifies the standard logger reset entry.
	msgResetSlog = "pkg slog reset message"
)

// TestRestorePkgLoggingState_RebindsStdLogToCurrentDefault exercises nested cleanup.
// Standard log output must not continue writing to the replaced logger.
func TestRestorePkgLoggingState_RebindsStdLogToCurrentDefault(t *testing.T) {
	restorePkgLoggingState(t)
	t.Setenv("OHM9996_LOGGING_LEVEL", "error")

	buf := new(bytes.Buffer)
	stale := core.NewJSON(buf, config.LevelDebug)
	core.SetDefault(stale)

	t.Run("inner", func(t *testing.T) {
		restorePkgLoggingState(t)
	})

	require.NotEqual(t, stale.Handler(), slog.Default().Handler())
	log.Print("probe after cleanup")
	stale.Flush()
	assert.Emptyf(t, buf.String(), "stdlib log must not route to the replaced logger")
}

// TestResetDefault_SynchronizesSlogAndAppliesNewEnv compares handlers after reset.
// The reset uses the environment configured by this test.
func TestResetDefault_SynchronizesSlogAndAppliesNewEnv(t *testing.T) {
	restorePkgLoggingState(t)

	t.Setenv("OHM9996_CLOUD_PROVIDER", "gcp")
	t.Setenv("OHM9996_LOGGING_LEVEL", "info")
	t.Setenv("OHM9996_LOGGING_OUTPUT", "stdout")

	logging.ResetDefault()

	assert.Equal(t, core.Default().Handler(), slog.Default().Handler())
}

func TestLoggingResetHelperProcess(t *testing.T) {
	if os.Getenv(envPkgResetHelper) != "1" {
		t.Skip("not running as pkg reset helper process")
	}

	mustSetEnvHelper("OHM9996_CLOUD_PROVIDER", "gcp")
	mustSetEnvHelper("OHM9996_LOGGING_LEVEL", "info")
	mustSetEnvHelper("OHM9996_LOGGING_OUTPUT", "stdout")

	logging.ResetDefault()

	logging.Info(msgResetLogging, keyModule, "pkg_reset")
	slog.Info(msgResetSlog, keyModule, "slog_reset")
	logging.Flush()
}

func TestLogging_ResetDefault_Subprocess(t *testing.T) {
	output := runPkgResetSubprocess(t)
	lines := extractJSONLogLines(output)
	verifyResetEntries(t, lines)
}

// restorePkgLoggingState restores the standard logger and refreshes the default after a test.
func restorePkgLoggingState(t *testing.T) {
	t.Helper()

	prevWriter := log.Writer()
	prevFlags := log.Flags()

	t.Cleanup(func() {
		// Restore stdlib log settings first: ResetDefault then re-binds log to the fresh handler
		// Slog.SetDefault instead of leaving it pointing at the closed previous logger.
		log.SetOutput(prevWriter)
		log.SetFlags(prevFlags)
		logging.ResetDefault()
	})
}

// runPkgResetSubprocess captures the output of the reset helper process.
func runPkgResetSubprocess(t *testing.T) string {
	t.Helper()

	executable, err := os.Executable()
	require.NoError(t, err)

	cmd := exec.CommandContext(t.Context(), executable, "-test.run=^TestLoggingResetHelperProcess$", "-test.v")

	cmd.Env = append(os.Environ(),
		envPkgResetHelper+"=1",
	)

	var out bytes.Buffer

	cmd.Stdout = &out
	cmd.Stderr = &out
	require.NoError(t, cmd.Run())

	return out.String()
}

// mustSetEnvHelper sets an environment variable or fails the helper process.
func mustSetEnvHelper(key, val string) {
	err := os.Setenv(key, val)
	if err != nil {
		panic(err)
	}
}

// verifyResetEntries checks both package and standard logger entries after reset.
func verifyResetEntries(t *testing.T, jsonLines []string) {
	t.Helper()
	require.Len(t, jsonLines, 2)

	entries := parseEntries(t, jsonLines)
	for _, entry := range entries {
		assert.NotEmpty(t, entry["timestamp"])
	}

	assert.True(t, findMatchingEntry(entries, msgResetLogging, "pkg_reset"))
	assert.True(t, findMatchingEntry(entries, msgResetSlog, "slog_reset"))
}
