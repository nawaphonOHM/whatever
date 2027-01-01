// This is the text that must appear at the top of source files.

package schema

import (
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

// IndexStatements returns one create statement per declared index.
func IndexStatements(table contracts.TableSchema, dialect contracts.Dialect) (map[contracts.IndexName]string, error) {
	err := validateSchemaInputs(table, dialect)
	if err != nil {
		return nil, err
	}

	return buildIndexStatementMap(table, dialect)
}

// buildIndexStatementMap renders each declared index keyed by its name.
func buildIndexStatementMap(
	table contracts.TableSchema, dialect contracts.Dialect,
) (map[contracts.IndexName]string, error) {
	specs := table.IndexSpecs()
	statements := make(map[contracts.IndexName]string, len(specs))
	for _, spec := range specs {
		statement, err := indexSQL(table, spec, dialect.Flavor())
		if err != nil {
			return nil, err
		}

		statements[contracts.IndexName(spec.Name)] = statement
	}

	return statements, nil
}
