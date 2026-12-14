package crud

import (
	"reflect"

	"github.com/huandu/go-sqlbuilder"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/fieldmap"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/table"
)

type insertInput struct {
	tableName  string
	fields     []reflect.StructField
	values     []any
	primaryKey reflect.StructField
}

type insertSQLInput struct {
	identity  *reflect.StructField
	tableName string
	columns   []string
	args      []any
}

func buildInsert[T contracts.TypedTable](
	metadata *table.Metadata[T], dialect contracts.Dialect, instance T,
) (insertData, error) {
	fields := metadata.Fields()
	values, err := fieldmap.Values(instance, fields)
	if err != nil {
		return insertData{}, err
	}
	input := insertInput{
		tableName: metadata.TableName(), fields: fields, values: values,
		primaryKey: metadata.PrimaryKey(),
	}
	return buildInsertSQL(input, dialect)
}

func buildInsertSQL(input insertInput, dialect contracts.Dialect) (insertData, error) {
	fields, err := insertFields(input.fields, input.values, input.primaryKey, dialect)
	if err != nil {
		return insertData{}, err
	}
	return compileInsert(insertSQLInput{
		tableName: input.tableName, columns: fields.columns, args: fields.args, identity: fields.identity,
	}, dialect)
}

func compileInsert(input insertSQLInput, dialect contracts.Dialect) (insertData, error) {
	flavor := dialect.Flavor()
	input.tableName = flavor.Quote(input.tableName)
	if len(input.columns) == 0 {
		return defaultInsert(input.tableName, input.identity, flavor)
	}
	return compileInsertColumns(input, flavor)
}

func compileInsertColumns(input insertSQLInput, flavor sqlbuilder.Flavor) (insertData, error) {
	builder := flavor.NewInsertBuilder().InsertInto(input.tableName).Cols(input.columns...).Values(input.args...)
	if input.identity != nil {
		column, err := fieldmap.Column(*input.identity)
		if err != nil {
			return insertData{}, err
		}
		builder.Returning(flavor.Quote(column))
	}
	query, builtArgs := builder.BuildWithFlavor(flavor)
	return insertData{query: query, args: builtArgs, returnsID: input.identity != nil}, nil
}

func defaultInsert(tableName string, identity *reflect.StructField, flavor sqlbuilder.Flavor) (insertData, error) {
	query := "INSERT INTO " + tableName + " DEFAULT VALUES"
	data := insertData{query: query}
	if identity == nil {
		return data, nil
	}
	column, err := fieldmap.Column(*identity)
	if err != nil {
		return insertData{}, err
	}
	data.query += " RETURNING " + flavor.Quote(column)
	data.returnsID = true
	return data, nil
}
