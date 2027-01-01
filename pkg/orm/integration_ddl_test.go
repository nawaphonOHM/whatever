//go:build testcontainers

// This is the text that must appear at the top of source files.

package orm_test

import (
	"context"
	"testing"

	"github.com/nawaphonOHM/whatever/v3/pkg/orm"
	"github.com/stretchr/testify/require"
)

func TestPostgresDDLValidateMatchesCreatedSchema(t *testing.T) {
	ctx, client := startIntegrationClient(t)
	metadata := newIntegrationMetadata(t, client)
	createIntegrationSchema(t, ctx, client, metadata)
	applyValidateMode(t, ctx, client, metadata)
}

func TestPostgresDDLValidateExitsOnMissingColumn(t *testing.T) {
	ctx, client := startIntegrationClient(t)
	metadata := newIntegrationMetadata(t, client)
	createIntegrationSchema(t, ctx, client, metadata)
	dropAgeColumn(t, ctx, client)

	exitCode, restoreExit := captureORMExit()

	defer restoreExit()

	session, err := orm.ApplyDDLWithMode(ctx, client, orm.DDLValidate, metadata)
	require.Nil(t, session)
	require.ErrorIs(t, err, orm.ErrSchemaMismatch)
	require.NotZero(t, exitCode())
}

// createIntegrationSchema creates the integration record table.
func createIntegrationSchema(
	t *testing.T, ctx context.Context, client *orm.Client, metadata *orm.Metadata[*integrationRecord],
) {

	t.Helper()

	repository, err := orm.NewRepository(client, metadata)
	require.NoError(t, err)
	require.NoError(t, repository.CreateSchema(ctx))
}

// applyValidateMode verifies the table against its metadata.
func applyValidateMode(t *testing.T, ctx context.Context, client *orm.Client, meta *orm.Metadata[*integrationRecord]) {
	t.Helper()

	session, err := orm.ApplyDDLWithMode(ctx, client, orm.DDLValidate, meta)
	require.NoError(t, err)
	require.NoError(t, session.Close(ctx))
}

// dropAgeColumn introduces schema drift by removing the age column.
func dropAgeColumn(t *testing.T, ctx context.Context, client *orm.Client) {
	t.Helper()

	_, err := client.Exec(ctx, `ALTER TABLE "orm_integration_records" DROP COLUMN "age"`)
	require.NoError(t, err)
}

// captureORMExit records requested exit codes and returns a restore function.
func captureORMExit() (func() int, func()) {
	exitCode := 0
	previous := orm.SetExitFunc(func(code int) { exitCode = code })

	return func() int { return exitCode }, func() { orm.SetExitFunc(previous) }
}
