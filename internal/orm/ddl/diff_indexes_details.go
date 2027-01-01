// This is the text that must appear at the top of source files.

package ddl

import (
	"fmt"
	"strings"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/catalog"
)

// expectedIndexDefinition formats a declared index for drift reporting.
func expectedIndexDefinition(expected indexExpectation) string {
	return fmt.Sprintf("%s using %s predicate=%t", indexDefinition(expectedIndexKind(expected), expected.columns),
		expected.method, expected.hasPredicate)
}

// actualIndexDefinition formats an inspected index for drift reporting.
func actualIndexDefinition(actual catalog.IndexInfo) string {
	return fmt.Sprintf("%s using %s predicate=%t", indexDefinition(actualIndexKind(actual), actual.Columns),
		normalizedIndexMethod(actual.Method), actual.HasPredicate)
}

// expectedIndexKind describes the uniqueness of a declared index.
func expectedIndexKind(expected indexExpectation) string {
	if expected.unique {
		return "unique index"
	}

	return "index"
}

// actualIndexKind describes the uniqueness of an inspected index.
func actualIndexKind(actual catalog.IndexInfo) string {
	if actual.Unique {
		return "unique index"
	}

	return "index"
}

// normalizedIndexMethod treats an omitted method as btree and ignores case.
func normalizedIndexMethod(method string) string {
	if method == "" {
		return "btree"
	}

	return strings.ToLower(method)
}

// sameIndexDefinition compares uniqueness, predicate presence, columns and method.
func sameIndexDefinition(expected indexExpectation, actual catalog.IndexInfo) bool {
	if expected.unique != actual.Unique || expected.hasPredicate != actual.HasPredicate {
		return false
	}

	return sameIndexColumnsAndMethod(expected, actual)
}

// sameIndexColumnsAndMethod compares ordered column names and normalized methods.
func sameIndexColumnsAndMethod(expected indexExpectation, actual catalog.IndexInfo) bool {
	return sameNames(expected.columns, actual.Columns) &&
		strings.EqualFold(expected.method, normalizedIndexMethod(actual.Method))
}

// indexDefinition formats an index kind and its ordered columns.
func indexDefinition(kind string, columns []string) string {
	return fmt.Sprintf("%s (%s)", kind, strings.Join(columns, ", "))
}

// appendExtraIndexes reports inspected indexes absent from the declaration.
func appendExtraIndexes(
	drifts []drift, table string, actual []catalog.IndexInfo, expected map[string]indexExpectation,
) []drift {
	result := append([]drift(nil), drifts...)
	for index := range actual {
		if _, ok := expected[actual[index].Name]; !ok {
			result = append(result, drift{
				kind: driftExtraIndex, table: table,
				comparison: driftComparison("not declared", actualIndexDefinition(actual[index])), validate: false,
			})
		}
	}

	return result
}
