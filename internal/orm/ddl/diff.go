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
	return appendOtherDrifts(table, info, dialect, append(diffSchemaDrifts(table, info), columnDrifts...))
}

func appendOtherDrifts(table contracts.TableSchema, info *catalog.TableInfo,
	dialect contracts.Dialect, drifts []drift,
) ([]drift, error) {
	otherDrifts, err := diffIndexAndChecks(table, info, dialect)
	if err != nil {
		return nil, err
	}
	comments, err := diffComments(table, info, dialect)
	if err != nil {
		return nil, err
	}
	result := append([]drift(nil), drifts...)
	result = append(result, otherDrifts...)
	return append(result, comments...), nil
}

func diffIndexAndChecks(table contracts.TableSchema, info *catalog.TableInfo,
	dialect contracts.Dialect,
) ([]drift, error) {
	indexes, err := diffDeclaredIndexes(table, info, dialect)
	if err != nil {
		return nil, err
	}
	return append(indexes, diffChecks(table, info, dialect)...), nil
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
