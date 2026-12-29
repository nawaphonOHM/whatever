package ddl

import (
	"fmt"
	"strings"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/catalog"
)

func expectedIndexDefinition(expected indexExpectation) string {
	return fmt.Sprintf("%s using %s predicate=%t", indexDefinition(expectedIndexKind(expected), expected.columns),
		expected.method, expected.hasPredicate)
}

func actualIndexDefinition(actual catalog.IndexInfo) string {
	return fmt.Sprintf("%s using %s predicate=%t", indexDefinition(actualIndexKind(actual), actual.Columns),
		normalizedIndexMethod(actual.Method), actual.HasPredicate)
}

func expectedIndexKind(expected indexExpectation) string {
	if expected.unique {
		return "unique index"
	}
	return "index"
}

func actualIndexKind(actual catalog.IndexInfo) string {
	if actual.Unique {
		return "unique index"
	}
	return "index"
}

func normalizedIndexMethod(method string) string {
	if method == "" {
		return "btree"
	}
	return strings.ToLower(method)
}

func sameIndexDefinition(expected indexExpectation, actual catalog.IndexInfo) bool {
	if expected.unique != actual.Unique || expected.hasPredicate != actual.HasPredicate {
		return false
	}
	return sameIndexColumnsAndMethod(expected, actual)
}

func sameIndexColumnsAndMethod(expected indexExpectation, actual catalog.IndexInfo) bool {
	return sameNames(expected.columns, actual.Columns) &&
		strings.EqualFold(expected.method, normalizedIndexMethod(actual.Method))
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
