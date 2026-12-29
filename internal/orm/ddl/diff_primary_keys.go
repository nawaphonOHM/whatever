package ddl

import (
	"reflect"
	"slices"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

func primaryKeyColumns(table contracts.TableSchema) ([]string, error) {
	keys := table.PrimaryKeys()
	columns := make([]string, 0, len(keys))
	for _, key := range keys {
		column, err := table.ColumnOf(key)
		if err != nil {
			return nil, err
		}
		columns = append(columns, column)
	}
	return columns, nil
}

func isPrimaryKeyField(table contracts.TableSchema, field reflect.StructField) bool {
	for _, key := range table.PrimaryKeys() {
		if sameColumnField(key, field) {
			return true
		}
	}
	return false
}

func isIdentityField(table contracts.TableSchema, field reflect.StructField) bool {
	for index := 0; index < table.FieldCount(); index++ {
		if sameColumnField(table.FieldAt(index), field) {
			return table.ColumnSpec(index).Identity != contracts.IdentityNone
		}
	}
	return false
}

func sameColumnField(left, right reflect.StructField) bool {
	return left.Name == right.Name && slices.Equal(left.Index, right.Index)
}
