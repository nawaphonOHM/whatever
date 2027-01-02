package crud

import (
	"errors"
	"testing"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/table"
	"github.com/stretchr/testify/require"
)

const (
	// expectedWriteTxCalls counts the write operations exercised by the transaction test.
	expectedWriteTxCalls = 4
	// namedUpdateAge is the age supplied to the named transactional update.
	namedUpdateAge = 30
	// namedUpdateID identifies the row in the named transactional update.
	namedUpdateID = 2
)

var (
	// ErrTransactionFailed simulates a failed transaction.
	ErrTransactionFailed = errors.New("transaction failed")
)

func TestNonReadRepositoryOperationsUseTransactions(t *testing.T) {
	executor := &fakeExecutor{}
	repository := testRepository(t, executor)
	record := &testRecord{ID: updatedRecordID, Name: "Ada", Age: updatedRecordAge}
	require.NoError(t, repository.Insert(t.Context(), record))
	require.NoError(t, repository.Update(t.Context(), record))

	_, err := repository.DeleteByKey(t.Context(), &testRecord{ID: updatedRecordID})
	require.NoError(t, err)
	require.NoError(t, repository.CreateSchema(t.Context()))
	require.Equal(t, expectedWriteTxCalls, executor.txCalls)
	require.Equal(t, []bool{true, true, true, true, true}, executor.execInTx)
}

func TestInsertReturningRunsQueryInsideTransaction(t *testing.T) {
	executor := &fakeExecutor{rows: []fakeRow{{columns: []string{"id"}, values: []any{generatedRecordID}}}}
	repository := testRepository(t, executor)
	err := repository.Insert(t.Context(), &testRecord{Name: testRecordName})
	require.NoError(t, err)
	require.Equal(t, []bool{true}, executor.queryInTx)
}

func TestWriteTransactionErrorPropagatesWithoutExecuting(t *testing.T) {
	want := ErrTransactionFailed
	executor := &fakeExecutor{txErr: &want}
	repository := testRepository(t, executor)
	err := repository.Update(t.Context(), &testRecord{ID: updatedRecordID})
	require.ErrorIs(t, err, want)
	require.Empty(t, executor.execs)
}

func TestNamedExecRunsInTransaction(t *testing.T) {
	executor := &fakeExecutor{affected: 1}
	repository := namedRepository(t, executor)
	_, err := repository.RunExec(
		t.Context(), "setAge", contracts.FunctionUpdate, namedUpdateAge, namedUpdateID,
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
