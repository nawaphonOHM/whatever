// This is the text that must appear at the top of source files.

package schema

import (
	"fmt"
	"reflect"
	"strings"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

// AddColumnSQL renders an ALTER TABLE statement for a mapped field.
func AddColumnSQL(table contracts.TableSchema, field reflect.StructField, dialect contracts.Dialect) (string, error) {
	err := validateSchemaInputs(table, dialect)
	if err != nil {
		return "", err
	}

	return addColumnStatement(table, field, dialect)
}

// addColumnStatement resolves the mapped column name before rendering its DDL.
func addColumnStatement(
	table contracts.TableSchema, field reflect.StructField, dialect contracts.Dialect,
) (string, error) {
	column, err := table.ColumnOf(field)
	if err != nil {
		return "", err
	}

	return makeAddColumnStatement(table, field, column, dialect)
}

// makeAddColumnStatement renders the type and generation clauses for an added column.
func makeAddColumnStatement(table contracts.TableSchema, field reflect.StructField, column string,
	dialect contracts.Dialect,
) (string, error) {
	index, err := fieldIndex(table, field)
	if err != nil {
		return "", err
	}

	primaryKey := isPrimaryKey(table, field)

	typeName, err := columnType(field, table.ColumnSpec(index), primaryKey, dialect)
	if err != nil {
		return "", err
	}

	definition := strings.Join([]string{dialect.Flavor().Quote(column), typeName}, " ")

	definition = addColumnGeneration(definition, table.ColumnSpec(index), dialect)

	return fmt.Sprintf("ALTER TABLE %s ADD COLUMN IF NOT EXISTS %s",
		quoteQualifiedName(dialect.Flavor(), table.QualifiedName()), definition), nil
}

// addColumnGeneration appends identity and default clauses when configured.
func addColumnGeneration(definition string, spec contracts.ColumnSpec, dialect contracts.Dialect) string {
	parts := []string{definition}
	if spec.Identity != contracts.IdentityNone {
		parts = append(parts, dialect.IdentityClause(spec.Identity))
	}

	if spec.Default != "" {
		parts = append(parts, "DEFAULT "+spec.Default)
	}

	return strings.Join(parts, " ")
}
