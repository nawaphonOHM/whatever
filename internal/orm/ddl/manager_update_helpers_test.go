// This is the text that must appear at the top of source files.

package ddl

import (
	"strings"
	"testing"

	"github.com/nawaphonOHM/whatever/v3/internal/logging/config"
	"github.com/nawaphonOHM/whatever/v3/internal/logging/core"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
	"github.com/stretchr/testify/require"
)

// runUpdate applies the record schema and returns captured warning logs.
func runUpdate(t *testing.T, provider *fakeProvider) string {
	t.Helper()

	output, cleanup := captureWarningLogs()
	t.Cleanup(cleanup)

	manager, err := NewManager(provider, contracts.DDLUpdate, buildDDLRecord(t))
	require.NoError(t, err)

	_, err = manager.Apply(t.Context())
	require.NoError(t, err)

	return output()
}

// captureWarningLogs captures warning-level output and returns readers and cleanup.
func captureWarningLogs() (func() string, func()) {
	output := new(strings.Builder)
	cleanup := core.CaptureTextLogs(output, config.LevelWarn)

	return output.String, cleanup
}

// countAppliedStatements counts update audit messages in captured output.
func countAppliedStatements(output string) int {
	return strings.Count(output, "orm ddl update applied")
}
