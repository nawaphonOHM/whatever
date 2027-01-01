// This is the text that must appear at the top of source files.

package ddl

import (
	"reflect"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/catalog"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/schema"
)

type (
	// columnDiff holds the declared and inspected columns for a table comparison.
	columnDiff struct {
		table    contracts.TableSchema
		dialect  contracts.Dialect
		actual   map[string]catalog.ColumnInfo
		expected map[string]struct{}
	}
)

// diffColumns compares declared fields and inspected columns for a table.
func diffColumns(table contracts.TableSchema, info *catalog.TableInfo, dialect contracts.Dialect) ([]drift, error) {
	comparison := &columnDiff{
		table: table, dialect: dialect, actual: columnsByName(info.Columns),
		expected: make(map[string]struct{}, table.FieldCount()),
	}

	var drifts []drift

	for index := 0; index < table.FieldCount(); index++ {
		field := table.FieldAt(index)

		fieldDrifts, err := comparison.diffField(index, field)
		if err != nil {
			return nil, err
		}

		drifts = append(drifts, fieldDrifts...)
	}

	return appendExtraColumns(drifts, table.TableName(), info.Columns, comparison.expected), nil
}

// columnsByName indexes inspected columns by name.
func columnsByName(columns []catalog.ColumnInfo) map[string]catalog.ColumnInfo {
	result := make(map[string]catalog.ColumnInfo, len(columns))
	for index := range columns {
		result[columns[index].Name] = columns[index]
	}

	return result
}

// diffField records a declared column and compares it with its inspected counterpart.
func (diff *columnDiff) diffField(index int, field reflect.StructField) ([]drift, error) {
	column, err := diff.table.ColumnOf(field)
	if err != nil {
		return nil, err
	}

	diff.expected[column] = struct{}{}

	actual, ok := diff.actual[column]
	if !ok {
		return diff.missingColumn(field, column)
	}

	return diff.compareColumn(index, field, column, actual)
}

// missingColumn describes an absent column and builds a fix for non-primary keys.
func (diff *columnDiff) missingColumn(field reflect.StructField, column string) ([]drift, error) {
	driftEntry := drift{
		kind: driftMissingColumn, table: diff.table.TableName(), column: column,
		comparison: driftComparison("present", "missing"), validate: true,
	}

	if isPrimaryKeyField(diff.table, field) {
		return []drift{driftEntry}, nil
	}

	statement, err := schema.AddColumnSQL(diff.table, field, diff.dialect)
	if err != nil {
		return nil, err
	}

	driftEntry.fixable = true
	driftEntry.notNull = !expectedNullable(diff.table, field)
	driftEntry.statement = statement

	return []drift{driftEntry}, nil
}
