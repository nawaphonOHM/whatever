// This is the text that must appear at the top of source files.

package ddl

import (
	"reflect"
	"strconv"
	"strings"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/catalog"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

// compareColumn collects type, nullability and column-specification differences.
func (diff *columnDiff) compareColumn(
	index int, field reflect.StructField, column string, actual catalog.ColumnInfo,
) ([]drift, error) {
	typeDrift, err := diff.columnTypeDrift(index, field, column, actual)
	if err != nil {
		return nil, err
	}

	nullabilityDrift := diff.columnNullabilityDrift(field, column, actual)

	return appendColumnSpecDrifts(columnSpecDriftInput{diff: diff, index: index, column: column, actual: actual},
		appendColumnDrifts(typeDrift, nullabilityDrift)), nil
}

// columnTypeDrift compares normalized declared and inspected column types.
func (diff *columnDiff) columnTypeDrift(
	index int, field reflect.StructField, column string, actual catalog.ColumnInfo,
) (*drift, error) {
	spec := diff.table.ColumnSpec(index)

	expected, err := expectedColumnType(diff.table, field, spec, diff.dialect)
	if err != nil {
		return nil, err
	}

	if strings.EqualFold(normalizedColumnType(diff.dialect, actual.Type), normalizedColumnType(diff.dialect, expected)) {
		return nil, nil
	}

	return &drift{
		kind: driftColumnType, table: diff.table.TableName(), column: column,
		comparison: driftComparison(expected, actual.Type), validate: true,
	}, nil
}

// columnNullabilityDrift reports an inspected nullability mismatch.
func (diff *columnDiff) columnNullabilityDrift(
	field reflect.StructField, column string, actual catalog.ColumnInfo,
) *drift {
	nullable := expectedNullable(diff.table, field)
	if actual.Nullable == nullable {
		return nil
	}

	return &drift{
		kind: driftNullability, table: diff.table.TableName(), column: column,
		comparison: driftComparison(strconv.FormatBool(nullable), strconv.FormatBool(actual.Nullable)),
		validate:   true,
	}
}

// appendColumnDrifts collects non-nil type and nullability differences.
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

// expectedNullable treats primary keys and identity fields as non-nullable.
func expectedNullable(table contracts.TableSchema, field reflect.StructField) bool {
	if isPrimaryKeyField(table, field) || isIdentityField(table, field) {
		return false
	}

	return !isNotNullField(table.NotNullFields(), field.Name)
}

// isNotNullField checks whether a field name is in the declared non-null set.
func isNotNullField(fields []reflect.StructField, name string) bool {
	for index := range fields {
		if fields[index].Name == name {
			return true
		}
	}

	return false
}
