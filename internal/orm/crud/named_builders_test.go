// This is the text that must appear at the top of source files.

package crud

import (
	"github.com/huandu/go-sqlbuilder"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/table"
)

// namedMetadata registers the query and write builders used by named-operation tests.
func namedMetadata() (*table.Metadata[*testRecord], error) {
	return table.NewBuilder(&testRecord{}).PrimaryKey("ID").
		Query("byAge", queryByAge).Update("setAge", updateAge).
		Delete("deleteByID", deleteByID).Insert("addRecord", insertRecord).Build()
}

// queryByAge builds a select filtered by the first parameter as age.
func queryByAge(builder *sqlbuilder.SelectBuilder, params ...any) (string, []any) {
	builder.Where(builder.E(`"age"`, params[0]))

	return builder.BuildWithFlavor(sqlbuilder.PostgreSQL)
}

// updateAge builds an update using age and ID parameters, in that order.
func updateAge(builder *sqlbuilder.UpdateBuilder, params ...any) (string, []any) {
	builder.Set(builder.Assign(`"age"`, params[0])).Where(builder.E(`"id"`, params[1]))

	return builder.BuildWithFlavor(sqlbuilder.PostgreSQL)
}

// deleteByID builds a delete filtered by the first parameter as ID.
func deleteByID(builder *sqlbuilder.DeleteBuilder, params ...any) (string, []any) {
	builder.Where(builder.E(`"id"`, params[0]))

	return builder.BuildWithFlavor(sqlbuilder.PostgreSQL)
}

// insertRecord builds an insert using the first parameter as the name.
func insertRecord(builder *sqlbuilder.InsertBuilder, params ...any) (string, []any) {
	builder.Cols(`"name"`).Values(params[0])

	return builder.BuildWithFlavor(sqlbuilder.PostgreSQL)
}
