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
	Name string `db:"name"`
	Age  int    `db:"age"`
}

func (*expressionRow) GetTableNameFor(reflect.Type) string { return "records" }

func TestCompareExpressionsBindArguments(t *testing.T) {
	field, _ := reflect.TypeFor[expressionRow]().FieldByName("Age")
	selectBuilder := sqlbuilder.PostgreSQL.NewSelectBuilder().Select("1")
	set := newTestSet(t, &selectBuilder.Cond)
	selectBuilder = set.OhmWhere(selectBuilder)(set.Equal2(&field, "5"))
	query, args := selectBuilder.Build()
	require.Equal(t, `SELECT 1 WHERE "age" = $1`, query)
	require.Equal(t, []any{"5"}, args)
}

func TestRegexExpressionsBindArguments(t *testing.T) {
	regexBuilder := sqlbuilder.PostgreSQL.NewSelectBuilder().Select("1")
	regexSet := newTestSet(t, &regexBuilder.Cond)
	regexBuilder = regexSet.OhmWhere(regexBuilder)(regexSet.Like1("name", regexp.MustCompile("^A.*")))
	regexQuery, regexArgs := regexBuilder.Build()
	require.Equal(t, `SELECT 1 WHERE "name" ~ $1`, regexQuery)
	require.Equal(t, []any{"^A.*"}, regexArgs)
}

func TestExpressionSetRejectsUnsafeIdentifiers(t *testing.T) {
	set := newTestSet(t, nil)
	expression := set.Equal1(`name"; DROP TABLE users;--`, "x")
	_, err := expression.SQLFor(set.owner)
	require.ErrorIs(t, err, contracts.ErrInvalidExpression)
	require.ErrorIs(t, set.Err(), contracts.ErrInvalidDBTag)
}

func TestExpressionVariants(t *testing.T) {
	field, _ := reflect.TypeFor[expressionRow]().FieldByName("Age")
	builder := sqlbuilder.PostgreSQL.NewSelectBuilder().Select("1")
	set := newTestSet(t, &builder.Cond)
	condition := set.And(
		set.NotEqual2(&field, expressionOne),
		set.MoreThan3("2", &field),
		set.LessThan4(&field, &field),
		set.NotLike2(&field, regexp.MustCompile("x")),
	)
	builder = set.OhmWhere(builder)(condition)
	query, args := builder.Build()
	require.Equal(t, `SELECT 1 WHERE ("age" <> $1 AND $2 > "age" AND "age" < "age" AND "age" !~ $3)`, query)
	require.Equal(t, []any{expressionOne, "2", "x"}, args)
}

func TestOhmSelect(t *testing.T) {
	field, _ := reflect.TypeFor[expressionRow]().FieldByName("Age")
	set := newTestSet(t, nil)
	selectBuilder := set.OhmSelect()(&field)
	selectBuilder.From(`"records"`)
	query, _ := selectBuilder.Build()
	require.Equal(t, `SELECT "age" FROM "records"`, query)
}

func TestOhmFrom(t *testing.T) {
	set := newTestSet(t, nil)
	fromBuilder := set.OhmFrom()("records")
	fromQuery, _ := fromBuilder.Select(expressionOne).Build()
	require.Equal(t, `SELECT 1 FROM "records"`, fromQuery)
}

func TestOhmWhere(t *testing.T) {
	whereBuilder := sqlbuilder.PostgreSQL.NewSelectBuilder()
	whereSet := newTestSet(t, &whereBuilder.Cond)
	whereBuilder = whereSet.OhmWhere(whereBuilder)(whereSet.Equal1("age", "7"))
	whereQuery, whereArgs := whereBuilder.Select(expressionOne).Build()
	require.Equal(t, `SELECT 1 WHERE "age" = $1`, whereQuery)
	require.Equal(t, []any{"7"}, whereArgs)
}
