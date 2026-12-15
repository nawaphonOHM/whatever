package ddl

import (
	"reflect"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/catalog"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/fieldmap"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/schema"
)

type columnDiff struct {
	table    contracts.TableSchema
	dialect  contracts.Dialect
	actual   map[string]catalog.ColumnInfo
	expected map[string]struct{}
}

func diffColumns(
	table contracts.TableSchema, info *catalog.TableInfo, dialect contracts.Dialect,
) ([]drift, error) {
	comparison := &columnDiff{
		table: table, dialect: dialect, actual: columnsByName(info.Columns),
		expected: make(map[string]struct{}, len(table.Fields())),
	}
	var drifts []drift
	for _, field := range table.Fields() {
		fieldDrifts, err := comparison.diffField(field)
		if err != nil {
			return nil, err
		}
		drifts = append(drifts, fieldDrifts...)
	}
	return appendExtraColumns(drifts, table.TableName(), info.Columns, comparison.expected), nil
}

func columnsByName(columns []catalog.ColumnInfo) map[string]catalog.ColumnInfo {
	result := make(map[string]catalog.ColumnInfo, len(columns))
	for _, column := range columns {
		result[column.Name] = column
	}
	return result
}

func (d *columnDiff) diffField(field reflect.StructField) ([]drift, error) {
	column, err := fieldmap.Column(field)
	if err != nil {
		return nil, err
	}
	d.expected[column] = struct{}{}
	actual, ok := d.actual[column]
	if !ok {
		return d.missingColumn(field, column)
	}
	return d.compareColumn(field, column, actual)
}

func (d *columnDiff) missingColumn(field reflect.StructField, column string) ([]drift, error) {
	driftEntry := drift{
		kind: driftMissingColumn, table: d.table.TableName(), column: column,
		comparison: driftComparison("present", "missing"), validate: true,
	}
	if field.Name == d.table.PrimaryKey().Name {
		return []drift{driftEntry}, nil
	}
	statement, err := schema.AddColumnSQL(d.table, field, d.dialect)
	if err != nil {
		return nil, err
	}
	driftEntry.fixable = true
	driftEntry.notNull = !expectedNullable(d.table, field)
	driftEntry.statement = statement
	return []drift{driftEntry}, nil
}
