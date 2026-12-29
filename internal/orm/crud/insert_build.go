package crud

import (
	"strings"

	"github.com/huandu/go-sqlbuilder"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/fieldmap"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/table"
)

type insertInput struct {
	mapping *fieldmap.Mapping
	values  []any
}

type insertSQLInput struct {
	tableName string
	columns   []string
	args      []any
	returning []string
}

func buildInsert[T contracts.TypedTable](
	metadata *table.Metadata[T], dialect contracts.Dialect, instance T,
) (insertData, error) {
	mapping := metadata.Mapping()
	values, err := mapping.Values(instance)
	if err != nil {
		return insertData{}, err
	}
	return buildInsertSQL(insertInput{mapping: mapping, values: values}, metadata, dialect)
}

func buildInsertSQL[T contracts.TypedTable](
	input insertInput, metadata *table.Metadata[T], dialect contracts.Dialect,
) (insertData, error) {
	fields := insertFields(input, metadata, dialect)
	return compileInsert(insertSQLInput{
		tableName: quoteTable(dialect.Flavor(), metadata.QualifiedName()),
		columns:   fields.columns, args: fields.args, returning: fields.returning,
	}, dialect)
}

func compileInsert(input insertSQLInput, dialect contracts.Dialect) (insertData, error) {
	flavor := dialect.Flavor()
	if len(input.columns) == 0 {
		return defaultInsert(input.tableName, input.returning, flavor), nil
	}
	return compileInsertColumns(input, flavor)
}

func compileInsertColumns(input insertSQLInput, flavor sqlbuilder.Flavor) (insertData, error) {
	builder := flavor.NewInsertBuilder().InsertInto(input.tableName).Cols(input.columns...).Values(input.args...)
	if len(input.returning) > 0 {
		builder.Returning(quotedInsertColumns(flavor, input.returning)...)
	}
	query, builtArgs := builder.BuildWithFlavor(flavor)
	return insertData{query: query, args: builtArgs, returns: len(input.returning) > 0}, nil
}

func defaultInsert(tableName string, returning []string, flavor sqlbuilder.Flavor) insertData {
	query := "INSERT INTO " + tableName + " DEFAULT VALUES"
	if len(returning) == 0 {
		return insertData{query: query}
	}
	return insertData{
		query: query + " RETURNING " + strings.Join(quotedInsertColumns(flavor, returning), ", "), returns: true,
	}
}
