package ddl

import (
	"fmt"
	"strings"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/catalog"
)

func expectedIndexDefinition(expected indexExpectation) string {
	if expected.unique {
		return indexDefinition("unique index", expected.columns)
	}
	return indexDefinition("index", expected.columns)
}

func actualIndexDefinition(actual catalog.IndexInfo) string {
	if actual.Unique {
		return indexDefinition("unique index", actual.Columns)
	}
	return indexDefinition("index", actual.Columns)
}

func indexDefinition(kind string, columns []string) string {
	return fmt.Sprintf("%s (%s)", kind, strings.Join(columns, ", "))
}

func appendExtraIndexes(
	drifts []drift, table string, actual []catalog.IndexInfo, expected map[string]indexExpectation,
) []drift {
	result := append([]drift(nil), drifts...)
	for _, index := range actual {
		if _, ok := expected[index.Name]; !ok {
			result = append(result, drift{
				kind: driftExtraIndex, table: table,
				comparison: driftComparison("not declared", actualIndexDefinition(index)), validate: false,
			})
		}
	}
	return result
}
