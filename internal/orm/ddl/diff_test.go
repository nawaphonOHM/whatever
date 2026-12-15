package ddl

import (
	"testing"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/catalog"
	"github.com/stretchr/testify/require"
)

func TestDiffMatchingSchemaHasNoDrifts(t *testing.T) {
	drifts, err := diffTable(buildDDLRecord(t), matchingRecordInfo(), fakeDialect{})
	require.NoError(t, err)
	require.Empty(t, drifts)
}

func TestDiffClassifiesColumnAndIndexMismatches(t *testing.T) {
	drifts, err := diffTable(buildDDLRecord(t), mismatchedRecordInfo(), fakeDialect{})
	require.NoError(t, err)
	require.Contains(t, driftKinds(drifts), driftNullability)
	require.Contains(t, driftKinds(drifts), driftColumnType)
	require.Contains(t, driftKinds(drifts), driftPrimaryKey)
	require.Contains(t, driftKinds(drifts), driftIndexMismatch)
}

func TestDiffMissingNotNullColumnAddsItNullable(t *testing.T) {
	info := matchingRecordInfo()
	info.Columns = []catalog.ColumnInfo{info.Columns[0], info.Columns[2]}
	drifts, err := diffTable(buildDDLRecord(t), info, fakeDialect{})
	require.NoError(t, err)
	missing := findDrift(t, drifts, driftMissingColumn, "name")
	require.True(t, missing.fixable)
	require.True(t, missing.notNull)
	require.NotContains(t, missing.statement, "NOT NULL")
}

func TestDiffExtrasAreExcludedFromValidateDrifts(t *testing.T) {
	info := matchingRecordInfo()
	info.Columns = append(info.Columns, catalog.ColumnInfo{Name: "legacy", Type: "TEXT", Nullable: true})
	info.Indexes = append(info.Indexes, catalog.IndexInfo{Name: "ix_legacy", Columns: []string{"legacy"}})
	drifts, err := diffTable(buildDDLRecord(t), info, fakeDialect{})
	require.NoError(t, err)
	require.Contains(t, driftKinds(drifts), driftExtraColumn)
	require.Contains(t, driftKinds(drifts), driftExtraIndex)
	require.Empty(t, validationDriftErrors(drifts))
}

func driftKinds(drifts []drift) []driftKind {
	kinds := make([]driftKind, 0, len(drifts))
	for _, item := range drifts {
		kinds = append(kinds, item.kind)
	}
	return kinds
}

func findDrift(t *testing.T, drifts []drift, kind driftKind, column string) drift {
	t.Helper()
	for _, item := range drifts {
		if matchesDrift(item, kind, column) {
			return item
		}
	}
	t.Fatalf("drift %q for column %q not found", kind, column)
	return drift{}
}

func matchesDrift(item drift, kind driftKind, column string) bool {
	return item.kind == kind && item.column == column
}
