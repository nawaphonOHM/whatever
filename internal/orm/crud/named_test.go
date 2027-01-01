// This is the text that must appear at the top of source files.

package crud

import (
	"testing"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/table"
	"github.com/stretchr/testify/require"
)

const (
	// namedRecordID identifies the row used in named query and update tests.
	namedRecordID = 2
	// namedRowAge is the age returned by the named query fixture.
	namedRowAge = 21
	// queryAge is the runtime age parameter for the named query.
	queryAge = 20
	// updatedAge is the runtime age parameter for the named update.
	updatedAge = 30
	// deletedID is the runtime ID parameter for the named delete.
	deletedID = 4
)

func TestNamedQueryUsesRuntimeParameters(t *testing.T) {
	executor := &fakeExecutor{affected: 1, rows: []fakeRow{{
		columns: []string{"id", "name", "age"}, values: []any{namedRecordID, "Ada", namedRowAge},
	}}}
	repository := namedRepository(t, executor)
	rows, err := repository.RunQuery(t.Context(), "byAge", queryAge)
	require.NoError(t, err)
	require.Len(t, rows, 1)
	require.Equal(t, `SELECT "name", "id", "age" FROM "records" WHERE "age" = $1`, executor.query)
	require.Equal(t, []any{queryAge}, executor.queryArgs)

	_, err = repository.RunExec(t.Context(), "unknown", contracts.FunctionDelete)
	require.ErrorIs(t, err, contracts.ErrUnknownFunction)
}

func TestNamedQueryNameIsOnlyARegistryKey(t *testing.T) {
	const (
		unusualName = `byAge'; DROP TABLE records; --`
		parameter   = `0 OR 1=1`
	)

	metadata, err := table.NewBuilder(&testRecord{}).PrimaryKey("ID").Query(unusualName, queryByAge).Build()
	require.NoError(t, err)

	executor := &fakeExecutor{}
	repository, err := NewRepository(executor, testDialect{}, metadata)
	require.NoError(t, err)

	_, err = repository.RunQuery(t.Context(), "byAge", parameter)
	require.ErrorIs(t, err, contracts.ErrUnknownFunction)

	_, err = repository.RunQuery(t.Context(), unusualName+" unregistered", parameter)
	require.ErrorIs(t, err, contracts.ErrUnknownFunction)
	require.Empty(t, executor.queryInTx)
	require.Empty(t, executor.query)

	_, err = repository.RunQuery(t.Context(), unusualName, parameter)
	require.NoError(t, err)
	require.Equal(t, `SELECT "name", "id", "age" FROM "records" WHERE "age" = $1`, executor.query)
	require.Equal(t, []any{parameter}, executor.queryArgs)
}

func TestNamedUpdateUsesRuntimeParameters(t *testing.T) {
	executor := &fakeExecutor{affected: 1}
	repository := namedRepository(t, executor)
	count, err := repository.RunExec(
		t.Context(), "setAge", contracts.FunctionUpdate, updatedAge, namedRecordID,
	)
	require.NoError(t, err)
	require.Equal(t, int64(1), count)
	require.Equal(t, `UPDATE "records" SET "age" = $1 WHERE "id" = $2`, executor.execs[0])
	require.Equal(t, []any{updatedAge, namedRecordID}, executor.execArgs[0])
}

func TestNamedDeleteAndInsertBuildersArePrefilled(t *testing.T) {
	executor := &fakeExecutor{affected: 1}
	repository := namedRepository(t, executor)
	_, err := repository.RunExec(t.Context(), "deleteByID", contracts.FunctionDelete, deletedID)
	require.NoError(t, err)
	require.Equal(t, `DELETE FROM "records" WHERE "id" = $1`, executor.execs[0])

	_, err = repository.RunExec(t.Context(), "addRecord", contracts.FunctionInsert, "Lin")
	require.NoError(t, err)
	require.Equal(t, `INSERT INTO "records" ("name") VALUES ($1)`, executor.execs[1])
	require.Equal(t, []any{"Lin"}, executor.execArgs[1])
}

// namedRepository constructs a repository with the named-operation fixtures registered.
func namedRepository(t *testing.T, executor *fakeExecutor) *Repository[*testRecord] {
	t.Helper()

	metadata, err := namedMetadata()
	require.NoError(t, err)

	repository, err := NewRepository(executor, testDialect{}, metadata)
	require.NoError(t, err)

	return repository
}
