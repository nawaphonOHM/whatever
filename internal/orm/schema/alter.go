package schema

import (
	"fmt"
	"reflect"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/fieldmap"
)

func AddColumnSQL(table contracts.TableSchema, field reflect.StructField, dialect contracts.Dialect) (string, error) {
	if err := validateSchemaInputs(table, dialect); err != nil {
		return "", err
	}
	return addColumnStatement(table, field, dialect)
}

func addColumnStatement(
	table contracts.TableSchema, field reflect.StructField, dialect contracts.Dialect,
) (string, error) {
	column, err := fieldmap.Column(field)
	if err != nil {
		return "", err
	}
	typeName, err := columnType(field, table.PrimaryKey(), dialect)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("ALTER TABLE %s ADD COLUMN IF NOT EXISTS %s %s",
		dialect.Flavor().Quote(table.TableName()), dialect.Flavor().Quote(column), typeName), nil
}
