// This is the text that must appear at the top of source files.

package expr

import (
	"reflect"
	"testing"

	"github.com/huandu/go-sqlbuilder"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
	"github.com/stretchr/testify/require"
)

type (
	// foreignExpressionRow supplies a field absent from the test mapping.
	foreignExpressionRow struct {
		Label string `db:"label"`
	}
)

// TestSetRejectsUnmappedColumn checks that an unknown column invalidates an expression.
func TestSetRejectsUnmappedColumn(t *testing.T) {
	set := newTestSet(t, nil)
	_, err := set.Equal1("label", "x").SQLFor(set.owner)
	require.ErrorIs(t, err, contracts.ErrInvalidExpression)
	require.ErrorIs(t, set.Err(), contracts.ErrUnknownField)
}

// TestSetRejectsForeignField checks that a field outside the mapping is rejected.
func TestSetRejectsForeignField(t *testing.T) {
	field, _ := reflect.TypeFor[foreignExpressionRow]().FieldByName("Label")
	set := newTestSet(t, nil)
	_, err := set.Equal2(&field, "x").SQLFor(set.owner)
	require.ErrorIs(t, err, contracts.ErrInvalidExpression)
	require.ErrorIs(t, set.Err(), contracts.ErrUnknownField)
}

// TestSetRejectsWrongTable checks that an unrelated table name is rejected.
func TestSetRejectsWrongTable(t *testing.T) {
	set := newTestSet(t, nil)
	set.OhmFrom()("other_records")
	require.ErrorIs(t, set.Err(), contracts.ErrUnknownTable)
}

// TestSetRejectsNilMetadata checks that a set cannot be initialized without metadata.
func TestSetRejectsNilMetadata(t *testing.T) {
	set := NewSet[*expressionRow](nil, nil, testDialect{})
	require.ErrorIs(t, set.Err(), contracts.ErrInvalidInstance)
}

// TestSetRejectsForeignExpression checks ownership before adding a WHERE condition.
func TestSetRejectsForeignExpression(t *testing.T) {
	set := newTestSet(t, nil)
	other := newTestSet(t, nil)
	condition := other.Equal1("age", "7")
	builder := sqlbuilder.PostgreSQL.NewSelectBuilder().Select("1")
	result := set.OhmWhere(builder)(condition)
	query, args := result.Build()
	require.Equal(t, "SELECT 1", query)
	require.Empty(t, args)
	require.ErrorIs(t, set.Err(), contracts.ErrForeignExpression)
}

// TestSetRejectsEmptyExpression checks that an empty WHERE expression is rejected.
func TestSetRejectsEmptyExpression(t *testing.T) {
	set := newTestSet(t, nil)
	builder := sqlbuilder.PostgreSQL.NewSelectBuilder().Select("1")
	set.OhmWhere(builder)(contracts.Expression{})
	require.ErrorIs(t, set.Err(), contracts.ErrInvalidExpression)
}

// TestSetCombinesExpressionsWithOr checks SQL and argument order for an OR condition.
func TestSetCombinesExpressionsWithOr(t *testing.T) {
	builder := sqlbuilder.PostgreSQL.NewSelectBuilder().Select("1")
	set := newTestSet(t, &builder.Cond)
	condition := set.Or(set.Equal1("age", "7"), set.Equal1("age", "8"))
	query, args := set.OhmWhere(builder)(condition).Build()
	require.Equal(t, `SELECT 1 WHERE ("age" = $1 OR "age" = $2)`, query)
	require.Equal(t, []any{"7", "8"}, args)
}
