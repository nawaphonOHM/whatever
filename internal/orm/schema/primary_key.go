package schema

import (
	"reflect"
	"slices"
	"strings"

	"github.com/huandu/go-sqlbuilder"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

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

func isPrimaryKey(metadata contracts.TableSchema, field reflect.StructField) bool {
	for _, key := range metadata.PrimaryKeys() {
		if sameStructField(key, field) {
			return true
		}
	}
	return false
}

func sameStructField(left, right reflect.StructField) bool {
	return left.Name == right.Name && slices.Equal(left.Index, right.Index)
}
