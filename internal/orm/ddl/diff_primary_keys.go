// This is the text that must appear at the top of source files.

package ddl

import (
	"reflect"
	"slices"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

// primaryKeyColumns resolves primary-key fields to their declared column names.
func primaryKeyColumns(table contracts.TableSchema) ([]string, error) {
	keys := table.PrimaryKeys()
	columns := make([]string, 0, len(keys))

	for index := range keys {
		column, err := table.ColumnOf(keys[index])
		if err != nil {
			return nil, err
		}

		columns = append(columns, column)
	}

	return columns, nil
}

// isPrimaryKeyField reports whether field is part of the declared primary key.
func isPrimaryKeyField(table contracts.TableSchema, field reflect.StructField) bool {
	keys := table.PrimaryKeys()
	for index := range keys {
		if sameColumnField(keys[index], field) {
			return true
		}
	}

	return false
}

// isIdentityField reports whether field has an identity column specification.
func isIdentityField(table contracts.TableSchema, field reflect.StructField) bool {
	for index := 0; index < table.FieldCount(); index++ {
		if sameColumnField(table.FieldAt(index), field) {
			return table.ColumnSpec(index).Identity != contracts.IdentityNone
		}
	}

	return false
}

// sameColumnField compares field names and index paths within their structs.
func sameColumnField(left, right reflect.StructField) bool {
	return left.Name == right.Name && slices.Equal(left.Index, right.Index)
}
