package crud

import (
	"github.com/huandu/go-sqlbuilder"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/table"
)

func namedMetadata() (*table.Metadata[*testRecord], error) {
	return table.NewBuilder(&testRecord{}).PrimaryKey("ID").
		Query("byAge", queryByAge).Update("setAge", updateAge).
		Delete("deleteByID", deleteByID).Insert("addRecord", insertRecord).Build()
}

func queryByAge(builder *sqlbuilder.SelectBuilder, params ...any) (string, []any) {
	builder.Where(builder.E(`"age"`, params[0]))
	return builder.BuildWithFlavor(sqlbuilder.PostgreSQL)
}

func updateAge(builder *sqlbuilder.UpdateBuilder, params ...any) (string, []any) {
	builder.Set(builder.Assign(`"age"`, params[0])).Where(builder.E(`"id"`, params[1]))
	return builder.BuildWithFlavor(sqlbuilder.PostgreSQL)
}

func deleteByID(builder *sqlbuilder.DeleteBuilder, params ...any) (string, []any) {
	builder.Where(builder.E(`"id"`, params[0]))
	return builder.BuildWithFlavor(sqlbuilder.PostgreSQL)
}

func insertRecord(builder *sqlbuilder.InsertBuilder, params ...any) (string, []any) {
	builder.Cols(`"name"`).Values(params[0])
	return builder.BuildWithFlavor(sqlbuilder.PostgreSQL)
}
