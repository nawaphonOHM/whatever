package ddl

import (
	"strings"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/catalog"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/fieldmap"
)

func appendExtraColumns(
	drifts []drift, table string, actual []catalog.ColumnInfo, expected map[string]struct{},
) []drift {
	result := append([]drift(nil), drifts...)
	for _, column := range actual {
		if _, ok := expected[column.Name]; !ok {
			result = append(result, drift{
				kind: driftExtraColumn, table: table, column: column.Name,
				comparison: driftComparison("not declared", column.Type), validate: false,
			})
		}
	}
	return result
}

func diffPrimaryKey(table contracts.TableSchema, info *catalog.TableInfo) []drift {
	expectedColumn, err := fieldmap.Column(table.PrimaryKey())
	if err != nil {
		return []drift{{
			kind: driftPrimaryKey, table: table.TableName(),
			comparison: driftComparison("valid primary key", err.Error()),
			validate:   true,
		}}
	}
	expected := []string{expectedColumn}
	if sameNames(expected, info.PrimaryKey) {
		return nil
	}
	return []drift{{
		kind: driftPrimaryKey, table: table.TableName(),
		comparison: driftComparison(strings.Join(expected, ", "), strings.Join(info.PrimaryKey, ", ")),
		validate:   true,
	}}
}

func sameNames(expected, actual []string) bool {
	if len(expected) != len(actual) {
		return false
	}
	return equalNameValues(expected, actual)
}

func equalNameValues(expected, actual []string) bool {
	for index := range expected {
		if !strings.EqualFold(expected[index], actual[index]) {
			return false
		}
	}
	return true
}
