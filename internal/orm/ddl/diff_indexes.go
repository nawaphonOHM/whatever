package ddl

import (
	"slices"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/catalog"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

type indexExpectation struct {
	statement    string
	method       string
	columns      []string
	unique       bool
	hasPredicate bool
}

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

func indexInfoMap(indexes []catalog.IndexInfo) map[string]catalog.IndexInfo {
	actual := make(map[string]catalog.IndexInfo, len(indexes))
	for _, index := range indexes {
		actual[index.Name] = index
	}
	return actual
}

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

func compareIndex(
	table, name string, expected indexExpectation, actualIndexes map[string]catalog.IndexInfo,
) []drift {
	actual, ok := actualIndexes[name]
	if !ok {
		return []drift{missingIndexDrift(table, expected)}
	}
	return compareExistingIndex(table, expected, actual)
}

func missingIndexDrift(table string, expected indexExpectation) drift {
	return drift{
		kind: driftMissingIndex, table: table,
		comparison: driftComparison(expectedIndexDefinition(expected), "missing"),
		fixable:    true, validate: true, statement: expected.statement,
	}
}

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
