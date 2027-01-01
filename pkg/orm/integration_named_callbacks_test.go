//go:build testcontainers

// This is the text that must appear at the top of source files.

package orm_test

import (
	"regexp"

	"github.com/nawaphonOHM/whatever/v3/pkg/orm"
	"github.com/nawaphonOHM/whatever/v3/pkg/sqlbuilder"
)

// regexQuery builds a named query matching names against a regular expression.
func regexQuery(client *orm.Client) orm.Query {
	return func(builder *sqlbuilder.SelectBuilder, params ...any) (string, []any) {
		pattern, ok := regexParameter(params)
		metadata, err := orm.NewTable(&integrationRecord{}).PrimaryKey("ID").Build()
		if !ok || err != nil {
			return "", nil
		}

		set := orm.Expressions(metadata, client.Dialect(), &builder.Cond)

		builder = set.OhmWhere(builder)(set.Like1("name", pattern))

		return builder.BuildWithFlavor(sqlbuilder.PostgreSQL)
	}
}

// regexParameter extracts a non-nil regular expression from the first parameter.
func regexParameter(params []any) (*regexp.Regexp, bool) {
	if len(params) == 0 {
		return nil, false
	}

	pattern, ok := params[0].(*regexp.Regexp)

	return pattern, ok && pattern != nil
}

// updateAge builds the named update of a record's age by ID.
func updateAge(builder *sqlbuilder.UpdateBuilder, params ...any) (string, []any) {
	builder.Set(builder.Assign(`"age"`, params[0])).Where(builder.E(`"id"`, params[1]))

	return builder.BuildWithFlavor(sqlbuilder.PostgreSQL)
}

// deleteByID builds the named deletion of a record by ID.
func deleteByID(builder *sqlbuilder.DeleteBuilder, params ...any) (string, []any) {
	builder.Where(builder.E(`"id"`, params[0]))

	return builder.BuildWithFlavor(sqlbuilder.PostgreSQL)
}

// insertRecord builds the named insertion of a record's name and age.
func insertRecord(builder *sqlbuilder.InsertBuilder, params ...any) (string, []any) {
	builder.Cols(`"name"`, `"age"`).Values(params[0], params[1])

	return builder.BuildWithFlavor(sqlbuilder.PostgreSQL)
}
