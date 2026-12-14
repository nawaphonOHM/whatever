package expr

import (
	"reflect"
	"regexp"
	"testing"

	"github.com/huandu/go-sqlbuilder"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
	"github.com/stretchr/testify/require"
)

const expressionOne = "1"

type testDialect struct{}

func (testDialect) Flavor() sqlbuilder.Flavor                     { return sqlbuilder.PostgreSQL }
func (testDialect) ColumnType(reflect.Type, bool) (string, error) { return "TEXT", nil }
func (testDialect) RegexOp(negate bool) string {
	return map[bool]string{true: "!~", false: "~"}[negate]
}

type expressionRow struct {
	Age int `db:"age"`
}

func TestCompareExpressionsBindArguments(t *testing.T) {
	field, _ := reflect.TypeFor[expressionRow]().FieldByName("Age")
	selectBuilder := sqlbuilder.PostgreSQL.NewSelectBuilder().Select("1")
	set := NewSet(&selectBuilder.Cond, testDialect{})
	selectBuilder.Where(string(set.Equal2(&field, "5")))
	query, args := selectBuilder.Build()
	require.Equal(t, `SELECT 1 WHERE "age" = $1`, query)
	require.Equal(t, []any{"5"}, args)
}

func TestRegexExpressionsBindArguments(t *testing.T) {
	regexBuilder := sqlbuilder.PostgreSQL.NewSelectBuilder().Select("1")
	regexSet := NewSet(&regexBuilder.Cond, testDialect{})
	regexBuilder.Where(string(regexSet.Like1("name", regexp.MustCompile("^A.*"))))
	regexQuery, regexArgs := regexBuilder.Build()
	require.Equal(t, `SELECT 1 WHERE "name" ~ $1`, regexQuery)
	require.Equal(t, []any{"^A.*"}, regexArgs)
}

func TestExpressionSetRejectsUnsafeIdentifiers(t *testing.T) {
	set := NewSet(nil, testDialect{})
	expression := set.Equal1(`name"; DROP TABLE users;--`, "x")
	require.Empty(t, expression)
	require.ErrorIs(t, set.Err(), contracts.ErrInvalidDBTag)
}

func TestExpressionVariants(t *testing.T) {
	field, _ := reflect.TypeFor[expressionRow]().FieldByName("Age")
	builder := sqlbuilder.PostgreSQL.NewSelectBuilder().Select("1")
	set := NewSet(&builder.Cond, testDialect{})
	builder.Where(
		string(set.NotEqual2(&field, expressionOne)),
		string(set.MoreThan3("2", &field)),
		string(set.LessThan4(&field, &field)),
		string(set.NotLike2(&field, regexp.MustCompile("x"))),
	)
	query, args := builder.Build()
	require.Equal(t, `SELECT 1 WHERE "age" <> $1 AND $2 > "age" AND "age" < "age" AND "age" !~ $3`, query)
	require.Equal(t, []any{expressionOne, "2", "x"}, args)
}

func TestCustomSelect(t *testing.T) {
	field, _ := reflect.TypeFor[expressionRow]().FieldByName("Age")
	set := NewSet(nil, testDialect{})
	selectBuilder := set.CustomSelect()(&field)
	selectBuilder.From(`"records"`)
	query, _ := selectBuilder.Build()
	require.Equal(t, `SELECT "age" FROM "records"`, query)
}

func TestCustomFrom(t *testing.T) {
	set := NewSet(nil, testDialect{})
	fromBuilder := set.CustomFrom()("records")
	fromQuery, _ := fromBuilder.Select(expressionOne).Build()
	require.Equal(t, `SELECT 1 FROM "records"`, fromQuery)
}

func TestCustomWhere(t *testing.T) {
	whereBuilder := sqlbuilder.PostgreSQL.NewSelectBuilder()
	whereSet := NewSet(&whereBuilder.Cond, testDialect{})
	where := sqlbuilder.NewWhereClause().AddWhereExpr(whereBuilder.Args, string(whereSet.Equal1("age", "7")))
	whereQuery, whereArgs := whereSet.CustomWhere(whereBuilder)(where).Select(expressionOne).Build()
	require.Equal(t, `SELECT 1 WHERE "age" = $1`, whereQuery)
	require.Equal(t, []any{"7"}, whereArgs)
}
