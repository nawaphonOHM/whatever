package ddl

import (
	"reflect"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/fieldmap"
)

func expectedIndexMap(
	table contracts.TableSchema, statements map[contracts.IndexName]string,
) (map[string]indexExpectation, error) {
	expected := make(map[string]indexExpectation)
	if err := addExpectedIndexes(expected, table.UniqueKeys(), true, statements); err != nil {
		return nil, err
	}
	if err := addExpectedIndexes(expected, table.Indexes(), false, statements); err != nil {
		return nil, err
	}
	return expected, nil
}

func addExpectedIndexes(
	expected map[string]indexExpectation, declared map[contracts.IndexName][]reflect.StructField,
	unique bool, statements map[contracts.IndexName]string,
) error {
	for name, fields := range declared {
		columns, err := indexColumnNames(fields)
		if err != nil {
			return err
		}
		expected[string(name)] = indexExpectation{
			statement: statements[name], columns: columns, unique: unique,
		}
	}
	return nil
}

func indexColumnNames(fields []reflect.StructField) ([]string, error) {
	columns := make([]string, 0, len(fields))
	for _, field := range fields {
		column, err := fieldmap.Column(field)
		if err != nil {
			return nil, err
		}
		columns = append(columns, column)
	}
	return columns, nil
}
