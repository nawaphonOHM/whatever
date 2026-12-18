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
	_, err = manager.Apply(context.Background())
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

func validateWithCapturedExit(t *testing.T, manager *Manager) (int, string, error) {
	t.Helper()
	output, cleanup := captureErrorLogs()
	defer cleanup()
	exitCode, restoreExit := captureExitCode()
	defer restoreExit()
	err := applyManager(manager)
	return exitCode(), output(), err
}

func captureErrorLogs() (func() string, func()) {
	output := new(strings.Builder)
	cleanup := core.CaptureTextLogs(output, config.LevelDebug)
	return output.String, cleanup
}

func captureExitCode() (func() int, func()) {
	exitCode := 0
	worker := central.DefaultWorker()
	previousExit := worker.ExitFunc()
	worker.SetExitFunc(func(code int) { exitCode = code })
	return func() int { return exitCode }, func() { worker.SetExitFunc(previousExit) }
}

func applyManager(manager *Manager) error {
	_, err := manager.Apply(context.Background())
	return err
}
