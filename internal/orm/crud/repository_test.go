// This is the text that must appear at the top of source files.

package crud

import (
	"testing"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
	"github.com/stretchr/testify/require"
)

func TestInsertWritesGeneratedPrimaryKey(t *testing.T) {
	executor := &fakeExecutor{rows: []fakeRow{{columns: []string{"id"}, values: []any{generatedRecordID}}}}
	repository := testRepository(t, executor)
	record := &testRecord{Name: testRecordName, Age: insertRecordAge}
	err := repository.Insert(t.Context(), record)
	require.NoError(t, err)
	require.Equal(t, generatedRecordID, record.ID)
	require.Equal(t, `INSERT INTO "records" ("name", "age") VALUES ($1, $2) RETURNING "id"`, executor.query)
	require.Equal(t, []any{testRecordName, insertRecordAge}, executor.queryArgs)
}

func TestFindByKeyScansMappedColumns(t *testing.T) {
	executor := &fakeExecutor{rows: []fakeRow{{
		columns: []string{"age", "id", "name"}, values: []any{foundRecordAge, foundRecordID, testRecordName},
	}}}
	repository := testRepository(t, executor)
	record, err := repository.FindByKey(t.Context(), &testRecord{ID: foundRecordID})
	require.NoError(t, err)
	require.Equal(t, &testRecord{ID: foundRecordID, Name: testRecordName, Age: foundRecordAge}, record)
	require.Equal(t, `SELECT "name", "id", "age" FROM "records" WHERE "id" = $1`, executor.query)
	require.Equal(t, []any{foundRecordID}, executor.queryArgs)
}

func TestFindByKeyReturnsNotFound(t *testing.T) {
	repository := testRepository(t, &fakeExecutor{})
	_, err := repository.FindByKey(t.Context(), &testRecord{ID: missingRecordID})
	require.ErrorIs(t, err, contracts.ErrNotFound)
}

func TestUpdateUsesBoundFieldsAndPrimaryKey(t *testing.T) {
	executor := &fakeExecutor{affected: 1}
	repository := testRepository(t, executor)
	err := repository.Update(t.Context(), &testRecord{
		ID: updatedRecordID, Name: "Grace", Age: updatedRecordAge,
	})
	require.NoError(t, err)
	require.Len(t, executor.execs, 1)
	require.Len(t, executor.execArgs, 1)
	require.Equal(t, `UPDATE "records" SET "name" = $1, "age" = $2 WHERE "id" = $3`, executor.execs[0])
	require.Equal(t, []any{"Grace", updatedRecordAge, updatedRecordID}, executor.execArgs[0])

	count, err := repository.DeleteByKey(t.Context(), &testRecord{ID: updatedRecordID})
	require.NoError(t, err)
	require.Equal(t, int64(1), count)
	require.Len(t, executor.execs, 2)
	require.Equal(t, `DELETE FROM "records" WHERE "id" = $1`, executor.execs[1])
}

func TestCreateSchemaRunsTableAndIndexStatements(t *testing.T) {
	executor := &fakeExecutor{}
	repository := testRepository(t, executor)
	require.NoError(t, repository.CreateSchema(t.Context()))
	require.Len(t, executor.execs, 2)
}
