package ddl

import (
	"reflect"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

type expectedIndexInput struct {
	table      contracts.TableSchema
	indexes    map[contracts.IndexName][]reflect.StructField
	statements map[contracts.IndexName]string
	unique     bool
}

func expectedIndexMap(
	table contracts.TableSchema, statements map[contracts.IndexName]string,
) (map[string]indexExpectation, error) {
	expected := make(map[string]indexExpectation)
	uniqueInput := expectedIndexInput{
		table: table, indexes: table.UniqueKeys(), unique: true, statements: statements,
	}
	if err := addExpectedIndexes(expected, uniqueInput); err != nil {
		return nil, err
	}
	indexInput := expectedIndexInput{table: table, indexes: table.Indexes(), statements: statements}
	if err := addExpectedIndexes(expected, indexInput); err != nil {
		return nil, err
	}
	return expected, nil
}

func addExpectedIndexes(expected map[string]indexExpectation, input expectedIndexInput) error {
	for name, fields := range input.indexes {
		columns, err := indexColumnNames(input.table, fields)
		if err != nil {
			return err
		}
		expected[string(name)] = indexExpectation{
			statement: input.statements[name], columns: columns, unique: input.unique,
		}
	}
	return nil
}

func indexColumnNames(table contracts.TableSchema, fields []reflect.StructField) ([]string, error) {
	columns := make([]string, 0, len(fields))
	for _, field := range fields {
		column, err := table.ColumnOf(field)
		if err != nil {
			return nil, err
		}
		columns = append(columns, column)
	}
	return columns, nil
}
