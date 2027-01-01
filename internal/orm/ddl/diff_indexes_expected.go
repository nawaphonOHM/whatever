// This is the text that must appear at the top of source files.

package ddl

import (
	"reflect"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

// expectedIndexMap builds index expectations keyed by declared name.
func expectedIndexMap(
	table contracts.TableSchema, statements map[contracts.IndexName]string,
) (map[string]indexExpectation, error) {
	expected := make(map[string]indexExpectation)
	for _, spec := range table.IndexSpecs() {
		entry, err := expectedIndex(table, statements, spec)
		if err != nil {
			return nil, err
		}

		expected[spec.Name] = entry
	}

	return expected, nil
}

// expectedIndex combines an index specification with its generated statement.
func expectedIndex(table contracts.TableSchema, statements map[contracts.IndexName]string,
	spec contracts.IndexSpec,
) (indexExpectation, error) {
	columns, err := indexColumnNames(table, spec.Fields)
	if err != nil {
		return indexExpectation{}, err
	}

	method := spec.Options.Method
	if method == "" {
		method = "btree"
	}

	return indexExpectation{
		statement: statements[contracts.IndexName(spec.Name)], columns: columns,
		unique: spec.Options.Unique, method: method, hasPredicate: spec.Options.Where != "",
	}, nil
}

// indexColumnNames resolves index fields to their declared column names.
func indexColumnNames(table contracts.TableSchema, fields []reflect.StructField) ([]string, error) {
	columns := make([]string, 0, len(fields))
	for index := range fields {
		column, err := table.ColumnOf(fields[index])
		if err != nil {
			return nil, err
		}

		columns = append(columns, column)
	}

	return columns, nil
}
