//go:build testcontainers

// This is the text that must appear at the top of source files.

package orm_test

import (
	"context"
	"regexp"
	"testing"

	"github.com/nawaphonOHM/whatever/v3/pkg/orm"
	"github.com/stretchr/testify/require"
)

func TestPostgresNamedSQLAndRegex(t *testing.T) {
	ctx, client := startIntegrationClient(t)
	repository := newIntegrationRepository(t, client)
	require.NoError(t, repository.CreateSchema(ctx))
	require.NoError(t, repository.Insert(ctx, &integrationRecord{Name: "Ada Lovelace", Age: integrationInitialAge}))
	assertNamedQuery(t, ctx, repository)
	assertNamedExec(t, ctx, repository)
}

// assertNamedQuery checks the age, regex, and unknown named queries.
func assertNamedQuery(t *testing.T, ctx context.Context, repository *orm.Repository[*integrationRecord]) {
	t.Helper()

	rows, err := repository.RunQuery(ctx, "byAge", integrationQueryAge)
	require.NoError(t, err)
	require.Len(t, rows, 1)

	rows, err = repository.RunQuery(ctx, "byName", regexp.MustCompile("^Ada"))
	require.NoError(t, err)
	require.Len(t, rows, 1)

	_, err = repository.RunQuery(ctx, "missing")
	require.ErrorIs(t, err, orm.ErrUnknownFunction)
}

// assertNamedExec checks named update, insert, delete, and unknown commands.
func assertNamedExec(t *testing.T, ctx context.Context, repository *orm.Repository[*integrationRecord]) {
	t.Helper()

	assertNamedUpdate(t, ctx, repository)

	_, err := repository.RunExec(ctx, "addRecord", orm.FunctionInsert, "Grace Hopper", integrationInsertedAge)
	require.NoError(t, err)

	count, err := repository.RunExec(ctx, "byID", orm.FunctionDelete, integrationRecordID)
	require.NoError(t, err)
	require.Equal(t, integrationAffectedRows, count)

	_, err = repository.RunExec(ctx, "missing", orm.FunctionDelete)
	require.ErrorIs(t, err, orm.ErrUnknownFunction)
}

// assertNamedUpdate checks the affected row count for the named age update.
func assertNamedUpdate(t *testing.T, ctx context.Context, repository *orm.Repository[*integrationRecord]) {
	t.Helper()

	count, err := repository.RunExec(
		ctx, "setAge", orm.FunctionUpdate, integrationExecAge, integrationRecordID,
	)
	require.NoError(t, err)
	require.Equal(t, integrationAffectedRows, count)
}
