package ddl

import (
	"context"
	"strings"
	"testing"

	"github.com/nawaphonOHM/whatever/v3/internal/logging/config"
	"github.com/nawaphonOHM/whatever/v3/internal/logging/core"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
	"github.com/stretchr/testify/require"
)

func runUpdate(t *testing.T, provider *fakeProvider) string {
	t.Helper()
	output, cleanup := captureWarningLogs()
	t.Cleanup(cleanup)
	manager, err := NewManager(provider, contracts.DDLUpdate, buildDDLRecord(t))
	require.NoError(t, err)
	_, err = manager.Apply(context.Background())
	require.NoError(t, err)
	return output()
}

func captureWarningLogs() (func() string, func()) {
	output := new(strings.Builder)
	cleanup := core.CaptureTextLogs(output, config.LevelWarn)
	return output.String, cleanup
}

func countAppliedStatements(output string) int {
	return strings.Count(output, "orm ddl update applied")
}
