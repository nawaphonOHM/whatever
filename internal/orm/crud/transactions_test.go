package crud

import (
	"context"
	"errors"
	"testing"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/table"
	"github.com/stretchr/testify/require"
)

const (
	expectedWriteTxCalls = 4
	namedUpdateAge       = 30
	namedUpdateID        = 2
)

func TestNonReadRepositoryOperationsUseTransactions(t *testing.T) {
	executor := &fakeExecutor{}
	repository := testRepository(t, executor)
	record := &testRecord{ID: updatedRecordID, Name: "Ada", Age: updatedRecordAge}
	require.NoError(t, repository.Insert(context.Background(), record))
	require.NoError(t, repository.Update(context.Background(), record))
	_, err := repository.DeleteByKey(context.Background(), &testRecord{ID: updatedRecordID})
	require.NoError(t, err)
	require.NoError(t, repository.CreateSchema(context.Background()))
	require.Equal(t, expectedWriteTxCalls, executor.txCalls)
	require.Equal(t, []bool{true, true, true, true, true}, executor.execInTx)
}

func TestInsertReturningRunsQueryInsideTransaction(t *testing.T) {
	executor := &fakeExecutor{rows: []fakeRow{{columns: []string{"id"}, values: []any{generatedRecordID}}}}
	repository := testRepository(t, executor)
	err := repository.Insert(context.Background(), &testRecord{Name: testRecordName})
	require.NoError(t, err)
	require.Equal(t, []bool{true}, executor.queryInTx)
}

func TestWriteTransactionErrorPropagatesWithoutExecuting(t *testing.T) {
	want := errors.New("transaction failed")
	executor := &fakeExecutor{txErr: &want}
	repository := testRepository(t, executor)
	err := repository.Update(context.Background(), &testRecord{ID: updatedRecordID})
	require.ErrorIs(t, err, want)
	require.Empty(t, executor.execs)
}

func TestNamedExecRunsInTransaction(t *testing.T) {
	executor := &fakeExecutor{affected: 1}
	repository := namedRepository(t, executor)
	_, err := repository.RunExec(
		context.Background(), "setAge", contracts.FunctionUpdate, namedUpdateAge, namedUpdateID,
	)
	require.NoError(t, err)
	require.Equal(t, []bool{true}, executor.execInTx)
}

func TestNewRepositoryWithReadBatchSizeRejectsZero(t *testing.T) {
	metadata, err := table.NewBuilder(&testRecord{}).PrimaryKey("ID").Build()
	require.NoError(t, err)
	_, err = NewRepositoryWithReadBatchSize(&fakeExecutor{}, testDialect{}, metadata, 0)
	require.ErrorIs(t, err, contracts.ErrInvalidReadBatchSize)
}
