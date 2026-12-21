package ddl

import (
	"github.com/nawaphonOHM/whatever/v3/internal/orm/catalog"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/schema"
)

func diffTable(
	table contracts.TableSchema, info *catalog.TableInfo, dialect contracts.Dialect,
) ([]drift, error) {
	if info == nil {
		return diffMissingTable(table, dialect)
	}
	return diffExistingTable(table, info, dialect)
}

func diffMissingTable(table contracts.TableSchema, dialect contracts.Dialect) ([]drift, error) {
	statements, err := schema.NewCreateTableBuilder(table, dialect).Build()
	if err != nil {
		return nil, err
	}
	return missingTableDrifts(table.TableName(), statements), nil
}

func missingTableDrifts(table string, statements []string) []drift {
	drifts := make([]drift, 0, len(statements))
	for index, statement := range statements {
		drifts = append(drifts, drift{
			kind: driftMissingTable, table: table,
			comparison: driftComparison("present", "missing"),
			fixable:    true, validate: index == 0, statement: statement,
		})
	}
	return drifts
}

func diffExistingTable(
	table contracts.TableSchema, info *catalog.TableInfo, dialect contracts.Dialect,
) ([]drift, error) {
	columnDrifts, err := diffColumnsAndPrimaryKey(table, info, dialect)
	if err != nil {
		return nil, err
	}
	indexDrifts, err := diffDeclaredIndexes(table, info, dialect)
	if err != nil {
		return nil, err
	}
	return append(columnDrifts, indexDrifts...), nil
}

func diffColumnsAndPrimaryKey(
	table contracts.TableSchema, info *catalog.TableInfo, dialect contracts.Dialect,
) ([]drift, error) {
	drifts, err := diffColumns(table, info, dialect)
	if err != nil {
		return nil, err
	}
	return append(drifts, diffPrimaryKey(table, info)...), nil
}

func diffDeclaredIndexes(
	table contracts.TableSchema, info *catalog.TableInfo, dialect contracts.Dialect,
) ([]drift, error) {
	statements, err := schema.IndexStatements(table, dialect)
	if err != nil {
		return nil, err
	}
	return diffIndexes(table, info, statements)
}
