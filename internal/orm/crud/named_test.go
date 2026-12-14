package crud

import (
	"context"
	"testing"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
	"github.com/stretchr/testify/require"
)

const (
	namedRecordID = 2
	namedRowAge   = 21
	queryAge      = 20
	updatedAge    = 30
	deletedID     = 4
)

func TestNamedQueryUsesRuntimeParameters(t *testing.T) {
	executor := &fakeExecutor{affected: 1, rows: []fakeRow{{
		columns: []string{"id", "name", "age"}, values: []any{namedRecordID, "Ada", namedRowAge},
	}}}
	repository := namedRepository(t, executor)
	rows, err := repository.RunQuery(context.Background(), "byAge", queryAge)
	require.NoError(t, err)
	require.Len(t, rows, 1)
	require.Equal(t, `SELECT "name", "id", "age" FROM "records" WHERE "age" = $1`, executor.query)
	require.Equal(t, []any{queryAge}, executor.queryArgs)
	_, err = repository.RunExec(context.Background(), "unknown", contracts.FunctionDelete)
	require.ErrorIs(t, err, contracts.ErrUnknownFunction)
}

func TestNamedUpdateUsesRuntimeParameters(t *testing.T) {
	executor := &fakeExecutor{affected: 1}
	repository := namedRepository(t, executor)
	count, err := repository.RunExec(
		context.Background(), "setAge", contracts.FunctionUpdate, updatedAge, namedRecordID,
	)
	require.NoError(t, err)
	require.Equal(t, int64(1), count)
	require.Equal(t, `UPDATE "records" SET "age" = $1 WHERE "id" = $2`, executor.execs[0])
	require.Equal(t, []any{updatedAge, namedRecordID}, executor.execArgs[0])
}

func TestNamedDeleteAndInsertBuildersArePrefilled(t *testing.T) {
	executor := &fakeExecutor{affected: 1}
	repository := namedRepository(t, executor)
	_, err := repository.RunExec(context.Background(), "deleteByID", contracts.FunctionDelete, deletedID)
	require.NoError(t, err)
	require.Equal(t, `DELETE FROM "records" WHERE "id" = $1`, executor.execs[0])
	_, err = repository.RunExec(context.Background(), "addRecord", contracts.FunctionInsert, "Lin")
	require.NoError(t, err)
	require.Equal(t, `INSERT INTO "records" ("name") VALUES ($1)`, executor.execs[1])
	require.Equal(t, []any{"Lin"}, executor.execArgs[1])
}

func namedRepository(t *testing.T, executor *fakeExecutor) *Repository[*testRecord] {
	t.Helper()
	metadata, err := namedMetadata()
	require.NoError(t, err)
	repository, err := NewRepository(executor, testDialect{}, metadata)
	require.NoError(t, err)
	return repository
}
