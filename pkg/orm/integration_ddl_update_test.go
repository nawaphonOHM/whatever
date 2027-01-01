//go:build testcontainers

// This is the text that must appear at the top of source files.

package orm_test

import (
	"context"
	"strings"
	"testing"

	"github.com/nawaphonOHM/whatever/v3/internal/logging/config"
	"github.com/nawaphonOHM/whatever/v3/internal/logging/core"
	"github.com/nawaphonOHM/whatever/v3/pkg/orm"
	"github.com/stretchr/testify/require"
)

func TestPostgresDDLUpdateRestoresColumnAndIndex(t *testing.T) {
	ctx, client := startIntegrationClient(t)
	metadata := newIntegrationMetadata(t, client)
	createIntegrationSchema(t, ctx, client, metadata)
	dropAgeColumn(t, ctx, client)

	output, cleanup := captureUpdateLogs()

	defer cleanup()

	applyUpdateMode(t, ctx, client, metadata)
	assertRestoredDDL(t, output())
	applyValidateMode(t, ctx, client, metadata)
}

// assertRestoredDDL checks that update logged the missing column and index.
func assertRestoredDDL(t *testing.T, output string) {
	t.Helper()
	require.Equal(t, integrationRestoredDDLCount, strings.Count(output, "orm ddl update applied"))
	require.Contains(t, output, "ADD COLUMN")
	require.Contains(t, output, "CREATE INDEX")
}

// applyUpdateMode applies schema updates and closes the resulting session.
func applyUpdateMode(t *testing.T, ctx context.Context, client *orm.Client, meta *orm.Metadata[*integrationRecord]) {
	t.Helper()

	session, err := orm.ApplyDDLWithMode(ctx, client, orm.DDLUpdate, meta)
	require.NoError(t, err)
	require.NoError(t, session.Close(ctx))
}

// captureUpdateLogs captures DDL update warnings until the returned cleanup runs.
func captureUpdateLogs() (func() string, func()) {
	output := new(strings.Builder)
	cleanup := core.CaptureTextLogs(output, config.LevelWarn)

	return output.String, cleanup
}
