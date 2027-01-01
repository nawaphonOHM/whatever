// This is the text that must appear at the top of source files.

package ddl

import (
	"slices"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/catalog"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

type (
	// indexExpectation captures the declared index definition and its creation SQL.
	indexExpectation struct {
		statement    string
		method       string
		columns      []string
		unique       bool
		hasPredicate bool
	}
)

// diffIndexes compares declared and inspected indexes, including unexpected indexes.
func diffIndexes(
	table contracts.TableSchema, info *catalog.TableInfo, statements map[contracts.IndexName]string,
) ([]drift, error) {
	expected, err := expectedIndexMap(table, statements)
	if err != nil {
		return nil, err
	}

	actual := indexInfoMap(info.Indexes)
	drifts := compareIndexes(table.TableName(), expected, actual)

	return appendExtraIndexes(drifts, table.TableName(), info.Indexes, expected), nil
}

// indexInfoMap indexes catalog entries by name.
func indexInfoMap(indexes []catalog.IndexInfo) map[string]catalog.IndexInfo {
	actual := make(map[string]catalog.IndexInfo, len(indexes))
	for index := range indexes {
		actual[indexes[index].Name] = indexes[index]
	}

	return actual
}

// compareIndexes compares declared indexes in name order for deterministic output.
func compareIndexes(
	table string, expected map[string]indexExpectation, actual map[string]catalog.IndexInfo,
) []drift {
	names := make([]string, 0, len(expected))
	for name := range expected {
		names = append(names, name)
	}

	slices.Sort(names)

	var drifts []drift

	for _, name := range names {
		drifts = append(drifts, compareIndex(table, name, expected[name], actual)...)
	}

	return drifts
}

// compareIndex reports a missing index or compares its existing definition.
func compareIndex(table, name string, expected indexExpectation, actualIndexes map[string]catalog.IndexInfo) []drift {
	actual, ok := actualIndexes[name]
	if !ok {
		return []drift{missingIndexDrift(table, expected)}
	}

	return compareExistingIndex(table, expected, actual)
}

// missingIndexDrift includes the creation statement for an absent index.
func missingIndexDrift(table string, expected indexExpectation) drift {
	return drift{
		kind: driftMissingIndex, table: table,
		comparison: driftComparison(expectedIndexDefinition(expected), "missing"),
		fixable:    true, validate: true, statement: expected.statement,
	}
}

// compareExistingIndex reports a mismatch in an existing index definition.
func compareExistingIndex(table string, expected indexExpectation, actual catalog.IndexInfo) []drift {
	if sameIndexDefinition(expected, actual) {
		return nil
	}

	return []drift{{
		kind: driftIndexMismatch, table: table,
		comparison: driftComparison(expectedIndexDefinition(expected), actualIndexDefinition(actual)),
		validate:   true,
	}}
}
