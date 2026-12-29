package ddl

import (
	"reflect"
	"testing"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/catalog"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/table"
	"github.com/stretchr/testify/require"
)

type ddlRecord struct {
	Name string `db:"name"`
	Age  int    `db:"age"`
	ID   int    `db:"id"`
}

func (*ddlRecord) GetTableNameFor(reflect.Type) string { return "records" }

type ddlAudit struct {
	Label string `db:"label"`
	ID    int    `db:"id"`
}

func (*ddlAudit) GetTableNameFor(reflect.Type) string { return "audits" }

func buildDDLRecord(t testing.TB) *table.Metadata[*ddlRecord] {
	t.Helper()
	metadata, err := table.NewBuilder(&ddlRecord{}).
		PrimaryKey("ID").NotNull("Name").Unique("uq_name", "Name").Index("ix_age", "Age").Build()
	require.NoError(t, err)
	return metadata
}

func buildDDLAudit(t testing.TB) *table.Metadata[*ddlAudit] {
	t.Helper()
	metadata, err := table.NewBuilder(&ddlAudit{}).PrimaryKey("ID").Build()
	require.NoError(t, err)
	return metadata
}

func matchingRecordInfo() *catalog.TableInfo {
	return &catalog.TableInfo{
		Name: "records",
		Columns: []catalog.ColumnInfo{
			{Name: "id", Type: "INTEGER", Nullable: false},
			{Name: "name", Type: "TEXT", Nullable: false},
			{Name: "age", Type: "INTEGER", Nullable: true},
		},
		PrimaryKey: []string{"id"},
		Indexes: []catalog.IndexInfo{
			{Name: "uq_name", Columns: []string{"name"}, Unique: true},
			{Name: "ix_age", Columns: []string{"age"}},
		},
	}
}

func mismatchedRecordInfo() *catalog.TableInfo {
	info := matchingRecordInfo()
	info.Columns[1].Nullable = true
	info.Columns[2].Type = "BIGINT"
	info.PrimaryKey = []string{"age"}
	info.Indexes[0].Unique = false
	return info
}

func unfixableAndExtraRecordInfo() *catalog.TableInfo {
	info := matchingRecordInfo()
	info.Columns[2].Type = "BIGINT"
	info.Columns = append(info.Columns, catalog.ColumnInfo{Name: "legacy", Type: "TEXT", Nullable: true})
	info.Indexes = append(info.Indexes, catalog.IndexInfo{Name: "ix_legacy", Columns: []string{"legacy"}})
	return info
}

func newFakeProvider(info *catalog.TableInfo) *fakeProvider {
	return &fakeProvider{
		executor: &fakeExecutor{}, inspector: &fakeInspector{
			tables: map[string]*catalog.TableInfo{"records": info},
		},
	}
}
