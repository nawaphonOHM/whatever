// This is the text that must appear at the top of source files.

package schema

import (
	"reflect"
	"slices"
	"strings"

	"github.com/huandu/go-sqlbuilder"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

// primaryKeyDefinition renders the ordered primary-key columns and optional constraint name.
func primaryKeyDefinition(metadata contracts.TableSchema, flavor sqlbuilder.Flavor) (string, error) {
	columns, err := indexColumns(metadata, metadata.PrimaryKeys(), flavor)
	if err != nil {
		return "", err
	}

	definition := "PRIMARY KEY (" + strings.Join(columns, ", ") + ")"
	if name := metadata.PrimaryKeyName(); name != "" {
		definition = "CONSTRAINT " + flavor.Quote(name) + " " + definition
	}

	return definition, nil
}

// isPrimaryKey reports whether the field is one of the table's primary-key fields.
func isPrimaryKey(metadata contracts.TableSchema, field reflect.StructField) bool {
	keys := metadata.PrimaryKeys()
	for index := range keys {
		if sameStructField(keys[index], field) {
			return true
		}
	}

	return false
}

// sameStructField compares a field's name and index path.
func sameStructField(left, right reflect.StructField) bool {
	return left.Name == right.Name && slices.Equal(left.Index, right.Index)
}
