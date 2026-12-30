//go:build testcontainers

package orm_test

import (
	"regexp"

	"github.com/nawaphonOHM/whatever/v3/pkg/orm"
	"github.com/nawaphonOHM/whatever/v3/pkg/sqlbuilder"
)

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

func regexParameter(params []any) (*regexp.Regexp, bool) {
	if len(params) == 0 {
		return nil, false
	}
	pattern, ok := params[0].(*regexp.Regexp)
	return pattern, ok && pattern != nil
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
	builder.Cols(`"name"`, `"age"`).Values(params[0], params[1])
	return builder.BuildWithFlavor(sqlbuilder.PostgreSQL)
}
