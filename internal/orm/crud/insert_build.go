package crud

import (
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
	identityColumn string
	tableName      string
	columns        []string
	args           []any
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
	fields, err := insertFields(input, identityColumn(metadata), dialect)
	if err != nil {
		return insertData{}, err
	}
	return compileInsert(insertSQLInput{
		tableName: metadata.TableName(), columns: fields.columns, args: fields.args,
		identityColumn: returningIdentityColumn(metadata, fields),
	}, dialect)
}

func identityColumn[T contracts.TypedTable](metadata *table.Metadata[T]) string {
	if metadata.IdentityPrimaryKey() {
		return metadata.PrimaryKeyColumn()
	}
	return ""
}

func returningIdentityColumn[T contracts.TypedTable](
	metadata *table.Metadata[T], fields insertFieldsResult,
) string {
	if fields.returnsID {
		return metadata.PrimaryKeyColumn()
	}
	return ""
}

func compileInsert(input insertSQLInput, dialect contracts.Dialect) (insertData, error) {
	flavor := dialect.Flavor()
	input.tableName = flavor.Quote(input.tableName)
	if len(input.columns) == 0 {
		return defaultInsert(input.tableName, input.identityColumn, flavor), nil
	}
	return compileInsertColumns(input, flavor)
}

func compileInsertColumns(input insertSQLInput, flavor sqlbuilder.Flavor) (insertData, error) {
	builder := flavor.NewInsertBuilder().InsertInto(input.tableName).Cols(input.columns...).Values(input.args...)
	if input.identityColumn != "" {
		builder.Returning(flavor.Quote(input.identityColumn))
	}
	query, builtArgs := builder.BuildWithFlavor(flavor)
	return insertData{query: query, args: builtArgs, returnsID: input.identityColumn != ""}, nil
}

func defaultInsert(tableName, identityColumn string, flavor sqlbuilder.Flavor) insertData {
	query := "INSERT INTO " + tableName + " DEFAULT VALUES"
	data := insertData{query: query}
	if identityColumn == "" {
		return data
	}
	data.query += " RETURNING " + flavor.Quote(identityColumn)
	data.returnsID = true
	return data
}
