// This is the text that must appear at the top of source files.

package ddl

import (
	"context"
	"testing"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/schema"
	"github.com/stretchr/testify/require"
)

const (
	// auditCreateStatementIndex is the position of the audit table's create statement.
	auditCreateStatementIndex = 5
	// createDropStatementCount is the number of cleanup statements for one table.
	createDropStatementCount = 1
)

func TestCreateDropsInReverseAndCreatesInRegistrationOrder(t *testing.T) {
	provider := &fakeProvider{executor: &fakeExecutor{}}
	manager, err := NewManager(provider, contracts.DDLCreate, buildDDLRecord(t), buildDDLAudit(t))
	require.NoError(t, err)

	session, err := manager.Apply(t.Context())
	require.NoError(t, err)
	require.Equal(t, []int{1, 1, 1, 1, 1, 1}, provider.executor.executionDepth)
	assertCreateTableOrder(t, provider)
	require.NoError(t, session.Close(t.Context()))
	require.Len(t, provider.executor.statements, auditCreateStatementIndex+1)
}

func TestCreateDropSessionDropsTablesOnlyOnce(t *testing.T) {
	provider := &fakeProvider{executor: &fakeExecutor{}}
	manager, err := NewManager(provider, contracts.DDLCreateDrop, buildDDLRecord(t))
	require.NoError(t, err)

	session, err := manager.Apply(t.Context())
	require.NoError(t, err)

	initialStatements := len(provider.executor.statements)

	registerSessionCleanup(t, session)
	assertSessionCloseDropsOnce(t, session, provider.executor, initialStatements)
}

// assertCreateTableOrder checks reverse drop order and registration create order.
func assertCreateTableOrder(t *testing.T, provider *fakeProvider) {
	t.Helper()
	require.GreaterOrEqual(t, len(provider.executor.statements), auditCreateStatementIndex+1)
	require.Equal(t, []string{
		schema.DropTableSQL("audits", provider.dialect.Flavor()),
		schema.DropTableSQL("records", provider.dialect.Flavor()),
	}, provider.executor.statements[:2])
	require.Contains(t, provider.executor.statements[2], `CREATE TABLE IF NOT EXISTS "records"`)
	require.Contains(t, provider.executor.statements[auditCreateStatementIndex], `CREATE TABLE IF NOT EXISTS "audits"`)
}

// assertSessionCloseDropsOnce checks that repeated closes do not repeat cleanup.
func assertSessionCloseDropsOnce(t *testing.T, session *Session, executor *fakeExecutor, initial int) {
	t.Helper()
	require.NoError(t, session.Close(t.Context()))
	require.Len(t, executor.statements, initial+createDropStatementCount)
	require.Equal(t, []int{1, 1}, executor.transactionDepth)
	require.NoError(t, session.Close(t.Context()))
	require.Len(t, executor.statements, initial+createDropStatementCount)
}

// registerSessionCleanup closes the session after the test and reports errors.
func registerSessionCleanup(t *testing.T, session *Session) {
	t.Helper()
	t.Cleanup(func() {
		err := session.Close(context.Background())
		if err != nil {
			t.Errorf("close DDL session: %v", err)
		}
	})
}
