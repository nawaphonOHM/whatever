package schema

import (
	"fmt"
	"reflect"
	"strings"

	"github.com/huandu/go-sqlbuilder"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

func createIndexes(metadata contracts.TableSchema, dialect contracts.Dialect) ([]string, error) {
	specs := metadata.IndexSpecs()
	statements := make([]string, 0, len(specs))
	for _, spec := range specs {
		statement, err := indexSQL(metadata, spec, dialect.Flavor())
		if err != nil {
			return nil, err
		}
		statements = append(statements, statement)
	}
	return statements, nil
}

func indexSQL(
	metadata contracts.TableSchema, spec contracts.IndexSpec, flavor sqlbuilder.Flavor,
) (string, error) {
	columns, err := indexColumns(metadata, spec.Fields, flavor)
	if err != nil {
		return "", err
	}
	unique := ""
	if spec.Options.Unique {
		unique = "UNIQUE "
	}
	statement := indexStatement(indexStatementInput{metadata: metadata, spec: spec, flavor: flavor},
		unique, strings.Join(columns, ", "))
	return statement, nil
}

type indexStatementInput struct {
	metadata contracts.TableSchema
	spec     contracts.IndexSpec
	flavor   sqlbuilder.Flavor
}

func indexStatement(input indexStatementInput, unique, columns string) string {
	statement := fmt.Sprintf("CREATE %sINDEX IF NOT EXISTS %s ON %s", unique, input.flavor.Quote(input.spec.Name),
		quoteQualifiedName(input.flavor, input.metadata.QualifiedName()))
	if input.spec.Options.Method != "" {
		statement += " USING " + input.spec.Options.Method
	}
	statement += " (" + columns + ")"
	if input.spec.Options.Where != "" {
		statement += " WHERE " + input.spec.Options.Where
	}
	return statement
}

func indexColumns(
	metadata contracts.TableSchema, fields []reflect.StructField, flavor sqlbuilder.Flavor,
) ([]string, error) {
	columns := make([]string, 0, len(fields))
	for _, field := range fields {
		column, err := metadata.ColumnOf(field)
		if err != nil {
			return nil, err
		}
		columns = append(columns, flavor.Quote(column))
	}
	return columns, nil
}
