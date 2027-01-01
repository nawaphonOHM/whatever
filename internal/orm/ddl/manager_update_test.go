// This is the text that must appear at the top of source files.

package ddl

import (
	"errors"
	"testing"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/catalog"
	"github.com/stretchr/testify/require"
)

const (
	// recordDDLStatementCount includes creation of the record table and both indexes.
	recordDDLStatementCount = 3
	// recordDDLIndexCount is the number of indexes declared on the record table.
	recordDDLIndexCount = 2
	// missingIndexDDLCount is the number of statements needed for one missing index.
	missingIndexDDLCount = 1
)

func TestUpdateCreatesMissingTableAndAuditsEachStatement(t *testing.T) {
	provider := newFakeProvider(nil)
	output := runUpdate(t, provider)
	require.Len(t, provider.executor.statements, recordDDLStatementCount)
	require.Equal(t, []int{1, 2, 2, 2}, provider.executor.transactionDepth)
	require.Equal(t, recordDDLStatementCount, countAppliedStatements(output))
	require.Contains(t, output, "level=WARN")
	require.NotContains(t, output, "level=ERROR")
}

func TestUpdateOnlyWarnsForUnfixableDrift(t *testing.T) {
	provider := newFakeProvider(unfixableAndExtraRecordInfo())
	output := runUpdate(t, provider)
	require.Empty(t, provider.executor.statements)
	require.Contains(t, output, "column type mismatch")
	require.Contains(t, output, "extra column")
	require.Contains(t, output, "extra index")
	require.NotContains(t, output, "level=ERROR")
}

func TestUpdateCreatesMissingIndex(t *testing.T) {
	info := matchingRecordInfo()

	info.Indexes = info.Indexes[:1]

	provider := newFakeProvider(info)
	output := runUpdate(t, provider)
	require.Len(t, provider.executor.statements, missingIndexDDLCount)
	require.Contains(t, provider.executor.statements[0], `CREATE INDEX IF NOT EXISTS "ix_age"`)
	require.Contains(t, output, "orm ddl update applied")
}

func TestUpdateAddsNotNullColumnAsNullable(t *testing.T) {
	info := matchingRecordInfo()

	info.Columns = []catalog.ColumnInfo{info.Columns[0], info.Columns[2]}

	provider := newFakeProvider(info)
	output := runUpdate(t, provider)
	require.Contains(t, provider.executor.statements[0], `ADD COLUMN IF NOT EXISTS "name" TEXT`)
	require.NotContains(t, provider.executor.statements[0], "NOT NULL")
	require.Contains(t, output, "not-null constraint not applied")
}

func TestUpdateLogsInspectionAndExecutionFailuresAsWarnings(t *testing.T) {
	provider := newFakeProvider(nil)

	provider.inspector.err = fakeInspectionError()

	output := runUpdate(t, provider)
	require.Contains(t, output, "inspection failed")
	require.Empty(t, provider.executor.statements)
}

func TestUpdateContinuesAfterStatementFailure(t *testing.T) {
	provider := newFakeProvider(nil)

	provider.executor.failAt = 1
	provider.executor.failErr = errors.New("statement failed")

	output := runUpdate(t, provider)
	require.Len(t, provider.executor.statements, recordDDLStatementCount)
	require.Equal(t, []int{1, 2, 2, 2}, provider.executor.transactionDepth)
	require.Contains(t, output, "orm ddl update statement failed")
	require.Equal(t, recordDDLIndexCount, countAppliedStatements(output))
	require.NotContains(t, output, "level=ERROR")
}
