package schema

import "github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"

// IndexStatements returns one create statement per declared index.
func IndexStatements(table contracts.TableSchema, dialect contracts.Dialect) (map[contracts.IndexName]string, error) {
	if err := validateSchemaInputs(table, dialect); err != nil {
		return nil, err
	}
	return buildIndexStatementMap(table, dialect)
}

func buildIndexStatementMap(
	table contracts.TableSchema, dialect contracts.Dialect,
) (map[contracts.IndexName]string, error) {
	specs := append(indexSpecs(table.UniqueKeys(), true), indexSpecs(table.Indexes(), false)...)
	statements := make(map[contracts.IndexName]string, len(specs))
	for _, spec := range specs {
		statement, err := indexSQL(table.TableName(), spec, dialect.Flavor())
		if err != nil {
			return nil, err
		}
		statements[spec.name] = statement
	}
	return statements, nil
}
