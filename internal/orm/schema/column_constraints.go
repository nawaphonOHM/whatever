package schema

import (
	"reflect"
	"strings"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

func addColumnConstraints(definition string, options columnOptions, index int) string {
	parts := appendColumnNullability([]string{definition}, options, index)
	parts = append(parts, columnGenerationParts(options.metadata.ColumnSpec(index), options.dialect)...)
	return strings.Join(parts, " ")
}

func appendColumnNullability(parts []string, options columnOptions, index int) []string {
	field := options.metadata.FieldAt(index)
	if options.required[field.Name] {
		return append(parts, "NOT NULL")
	}
	return parts
}

func columnGenerationParts(spec contracts.ColumnSpec, dialect contracts.Dialect) []string {
	parts := make([]string, 0, 2)
	if spec.Identity != contracts.IdentityNone {
		parts = append(parts, dialect.IdentityClause(spec.Identity))
	}
	if spec.Default != "" {
		parts = append(parts, "DEFAULT "+spec.Default)
	}
	return parts
}

func fieldIndex(table contracts.TableSchema, target reflect.StructField) (int, error) {
	for index := 0; index < table.FieldCount(); index++ {
		if sameStructField(table.FieldAt(index), target) {
			return index, nil
		}
	}
	return 0, contracts.ErrUnknownField
}
