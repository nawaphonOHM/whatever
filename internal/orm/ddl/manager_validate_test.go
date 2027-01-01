// This is the text that must appear at the top of source files.

package ddl

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/nawaphonOHM/whatever/v3/internal/logging/central"
	"github.com/nawaphonOHM/whatever/v3/internal/logging/config"
	"github.com/nawaphonOHM/whatever/v3/internal/logging/core"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
	"github.com/stretchr/testify/require"
)

func TestValidateAcceptsMatchingCatalog(t *testing.T) {
	provider := newFakeProvider(matchingRecordInfo())
	manager, err := NewManager(provider, contracts.DDLValidate, buildDDLRecord(t))
	require.NoError(t, err)

	_, err = manager.Apply(t.Context())
	require.NoError(t, err)
	require.Equal(t, []string{"records"}, provider.inspector.calls)
	require.Empty(t, provider.executor.statements)
}

func TestValidateMismatchLogsAndExitsAbnormally(t *testing.T) {
	provider := newFakeProvider(matchingRecordInfo())

	provider.inspector.tables["records"].Columns[2].Type = "BIGINT"

	manager, err := NewManager(provider, contracts.DDLValidate, buildDDLRecord(t))
	require.NoError(t, err)

	exitCode, output, err := validateWithCapturedExit(t, manager)
	require.ErrorIs(t, err, ErrSchemaMismatch)
	require.NotZero(t, exitCode)
	require.Contains(t, output, "level=ERROR")
	require.Contains(t, output, "column type mismatch")
}

func TestValidateInspectionErrorExitsAbnormally(t *testing.T) {
	inspectionErr := errors.New("inspection failed")
	provider := newFakeProvider(nil)

	provider.inspector.err = inspectionErr

	manager, err := NewManager(provider, contracts.DDLValidate, buildDDLRecord(t))
	require.NoError(t, err)

	exitCode, output, err := validateWithCapturedExit(t, manager)
	require.ErrorIs(t, err, ErrSchemaMismatch)
	require.ErrorIs(t, err, inspectionErr)
	require.NotZero(t, exitCode)
	require.Contains(t, output, "inspect table")
}

// validateWithCapturedExit applies the manager while capturing logs and its exit code.
func validateWithCapturedExit(t *testing.T, manager *Manager) (int, string, error) {
	t.Helper()

	output, cleanup := captureErrorLogs()

	defer cleanup()

	exitCode, restoreExit := captureExitCode()

	defer restoreExit()

	err := applyManager(manager)

	return exitCode(), output(), err
}

// captureErrorLogs captures debug-level and higher output, including validation errors.
func captureErrorLogs() (func() string, func()) {
	output := new(strings.Builder)
	cleanup := core.CaptureTextLogs(output, config.LevelDebug)

	return output.String, cleanup
}

// captureExitCode replaces the worker exit function and returns access and restore functions.
func captureExitCode() (func() int, func()) {
	exitCode := 0
	worker := central.DefaultWorker()
	previousExit := worker.ExitFunc()
	worker.SetExitFunc(func(code int) { exitCode = code })

	return func() int { return exitCode }, func() { worker.SetExitFunc(previousExit) }
}

// applyManager applies a manager with a background context and returns its error.
func applyManager(manager *Manager) error {
	_, err := manager.Apply(context.Background())
	return err
}
