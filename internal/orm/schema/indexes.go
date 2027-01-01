// This is the text that must appear at the top of source files.

package schema

import (
	"fmt"
	"reflect"
	"strings"

	"github.com/huandu/go-sqlbuilder"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

type (
	// indexStatementInput collects the context needed to render an index definition.
	indexStatementInput struct {
		metadata contracts.TableSchema
		spec     contracts.IndexSpec
		flavor   sqlbuilder.Flavor
	}
)

// createIndexes renders each declared index in metadata order.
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

// indexSQL resolves indexed columns and renders the index definition.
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

// indexStatement assembles index options around the already-quoted columns.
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

// indexColumns resolves and quotes the column for each indexed field.
func indexColumns(
	metadata contracts.TableSchema, fields []reflect.StructField, flavor sqlbuilder.Flavor,
) ([]string, error) {
	columns := make([]string, 0, len(fields))
	for index := range fields {
		column, err := metadata.ColumnOf(fields[index])
		if err != nil {
			return nil, err
		}

		columns = append(columns, flavor.Quote(column))
	}

	return columns, nil
}
