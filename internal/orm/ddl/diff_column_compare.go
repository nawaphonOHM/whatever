package ddl

import (
	"reflect"
	"strconv"
	"strings"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/catalog"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

func (d *columnDiff) compareColumn(
	index int, field reflect.StructField, column string, actual catalog.ColumnInfo,
) ([]drift, error) {
	typeDrift, err := d.columnTypeDrift(index, field, column, actual)
	if err != nil {
		return nil, err
	}
	nullabilityDrift := d.columnNullabilityDrift(field, column, actual)
	return appendColumnSpecDrifts(columnSpecDriftInput{diff: d, index: index, column: column, actual: actual},
		appendColumnDrifts(typeDrift, nullabilityDrift)), nil
}

func (d *columnDiff) columnTypeDrift(
	index int, field reflect.StructField, column string, actual catalog.ColumnInfo,
) (*drift, error) {
	spec := d.table.ColumnSpec(index)
	expected, err := expectedColumnType(d.table, field, spec, d.dialect)
	if err != nil {
		return nil, err
	}
	if strings.EqualFold(normalizedColumnType(d.dialect, actual.Type), normalizedColumnType(d.dialect, expected)) {
		return nil, nil
	}
	return &drift{
		kind: driftColumnType, table: d.table.TableName(), column: column,
		comparison: driftComparison(expected, actual.Type), validate: true,
	}, nil
}

func (d *columnDiff) columnNullabilityDrift(
	field reflect.StructField, column string, actual catalog.ColumnInfo,
) *drift {
	nullable := expectedNullable(d.table, field)
	if actual.Nullable == nullable {
		return nil
	}
	return &drift{
		kind: driftNullability, table: d.table.TableName(), column: column,
		comparison: driftComparison(strconv.FormatBool(nullable), strconv.FormatBool(actual.Nullable)),
		validate:   true,
	}
}

func appendColumnDrifts(typeDrift, nullDrift *drift) []drift {
	var drifts []drift
	if typeDrift != nil {
		drifts = append(drifts, *typeDrift)
	}
	if nullDrift != nil {
		drifts = append(drifts, *nullDrift)
	}
	return drifts
}

func expectedNullable(table contracts.TableSchema, field reflect.StructField) bool {
	if isPrimaryKeyField(table, field) || isIdentityField(table, field) {
		return false
	}
	return !isNotNullField(table.NotNullFields(), field.Name)
}

func isNotNullField(fields []reflect.StructField, name string) bool {
	for _, field := range fields {
		if field.Name == name {
			return true
		}
	}
	return false
}
