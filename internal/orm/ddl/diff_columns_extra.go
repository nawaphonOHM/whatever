// This is the text that must appear at the top of source files.

package ddl

import (
	"strings"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/catalog"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

// appendExtraColumns reports inspected columns that are not declared in the schema.
func appendExtraColumns(
	drifts []drift, table string, actual []catalog.ColumnInfo, expected map[string]struct{},
) []drift {
	result := append([]drift(nil), drifts...)
	for index := range actual {
		column := &actual[index]
		if _, ok := expected[column.Name]; !ok {
			result = append(result, drift{
				kind: driftExtraColumn, table: table, column: column.Name,
				comparison: driftComparison("not declared", column.Type), validate: false,
			})
		}
	}

	return result
}

// diffPrimaryKey compares declared and inspected primary-key columns in order.
func diffPrimaryKey(table contracts.TableSchema, info *catalog.TableInfo) []drift {
	expected, err := primaryKeyColumns(table)
	if err != nil {
		return []drift{{
			kind: driftPrimaryKey, table: table.TableName(),
			comparison: driftComparison("valid primary key", err.Error()),
			validate:   true,
		}}
	}

	if sameNames(expected, info.PrimaryKey) {
		return nil
	}

	return []drift{{
		kind: driftPrimaryKey, table: table.TableName(),
		comparison: driftComparison(strings.Join(expected, ", "), strings.Join(info.PrimaryKey, ", ")),
		validate:   true,
	}}
}

// sameNames compares ordered names case-insensitively, including their lengths.
func sameNames(expected, actual []string) bool {
	if len(expected) != len(actual) {
		return false
	}

	return equalNameValues(expected, actual)
}

// equalNameValues compares each expected name with its actual counterpart.
func equalNameValues(expected, actual []string) bool {
	for index := range expected {
		if !strings.EqualFold(expected[index], actual[index]) {
			return false
		}
	}

	return true
}
