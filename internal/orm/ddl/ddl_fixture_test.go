// This is the text that must appear at the top of source files.

package ddl

import (
	"reflect"
	"testing"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/catalog"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/table"
	"github.com/stretchr/testify/require"
)

type (
	// ddlRecord is the records table model used by the basic DDL fixtures.
	ddlRecord struct {
		Name string `db:"name"`
		Age  int    `db:"age"`
		ID   int    `db:"id"`
	}

	// ddlAudit supplies a second table for testing registration and drop order.
	ddlAudit struct {
		Label string `db:"label"`
		ID    int    `db:"id"`
	}
)

// GetTableNameFor names the records table independently of the model type.
func (*ddlRecord) GetTableNameFor(reflect.Type) string { return "records" }

// GetTableNameFor names the audit table independently of the model type.
func (*ddlAudit) GetTableNameFor(reflect.Type) string { return "audits" }

// buildDDLRecord builds the record schema with its primary key and indexes.
func buildDDLRecord(tb testing.TB) *table.Metadata[*ddlRecord] {
	tb.Helper()

	metadata, err := table.NewBuilder(&ddlRecord{}).
		PrimaryKey("ID").NotNull("Name").Unique("uq_name", "Name").Index("ix_age", "Age").Build()
	require.NoError(tb, err)

	return metadata
}

// buildDDLAudit builds the audit schema with its primary key.
func buildDDLAudit(tb testing.TB) *table.Metadata[*ddlAudit] {
	tb.Helper()

	metadata, err := table.NewBuilder(&ddlAudit{}).PrimaryKey("ID").Build()
	require.NoError(tb, err)

	return metadata
}

// matchingRecordInfo returns catalog metadata matching the record schema.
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

// mismatchedRecordInfo introduces nullability, type, primary key, and index drift.
func mismatchedRecordInfo() *catalog.TableInfo {
	info := matchingRecordInfo()

	info.Columns[1].Nullable = true
	info.Columns[2].Type = "BIGINT"
	info.PrimaryKey = []string{"age"}
	info.Indexes[0].Unique = false

	return info
}

// unfixableAndExtraRecordInfo adds type drift and undeclared database objects.
func unfixableAndExtraRecordInfo() *catalog.TableInfo {
	info := matchingRecordInfo()

	info.Columns[2].Type = "BIGINT"
	info.Columns = append(info.Columns, catalog.ColumnInfo{Name: "legacy", Type: "TEXT", Nullable: true})
	info.Indexes = append(info.Indexes, catalog.IndexInfo{Name: "ix_legacy", Columns: []string{"legacy"}})

	return info
}

// newFakeProvider supplies an executor and catalog entry for the records table.
func newFakeProvider(info *catalog.TableInfo) *fakeProvider {
	return &fakeProvider{
		executor: &fakeExecutor{}, inspector: &fakeInspector{
			tables: map[string]*catalog.TableInfo{"records": info},
		},
	}
}
