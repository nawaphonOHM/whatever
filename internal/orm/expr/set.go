// This is the text that must appear at the top of source files.

package expr

import (
	"reflect"
	"regexp"

	"github.com/huandu/go-sqlbuilder"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/fieldmap"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/table"
)

type (
	// Set builds expressions belonging to one table and retains the first error.
	Set struct {
		cond      *sqlbuilder.Cond
		mapping   *fieldmap.Mapping
		owner     *contracts.ExpressionOwner
		dialect   contracts.Dialect
		err       error
		tableName contracts.QualifiedName
	}
)

var (
	// expressionIdentifierPattern restricts unquoted names to simple SQL identifiers.
	expressionIdentifierPattern = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)
)

// NewSet binds expressions to metadata, a condition builder, and a SQL dialect.
func NewSet[T contracts.TypedTable](
	metadata *table.Metadata[T], cond *sqlbuilder.Cond, dialect contracts.Dialect,
) *Set {

	set := &Set{
		cond:  ensureCondition(cond),
		owner: contracts.NewExpressionOwner(), dialect: dialect,
	}
	initializeSet(set, metadata)

	return set
}

// ensureCondition supplies a condition builder when the caller provides none.
func ensureCondition(condition *sqlbuilder.Cond) *sqlbuilder.Cond {
	if condition == nil {
		return sqlbuilder.NewCond()
	}

	return condition
}

// Err returns the first error encountered while building expressions.
func (set *Set) Err() error { return set.err }

// quoteName validates a mapped column before quoting it for the dialect.
func (set *Set) quoteName(name string) (string, error) {
	if set.err != nil {
		return "", set.err
	}

	err := set.validateColumn(name)
	if err != nil {
		return "", err
	}

	return set.dialect.Flavor().Quote(name), nil
}

// quoteField rejects nil fields before resolving their mapped column.
func (set *Set) quoteField(field *reflect.StructField) (string, error) {
	if field == nil {
		return "", contracts.ErrUnknownField
	}

	return set.quoteMappedField(field)
}

// quoteMappedField resolves and quotes a field belonging to the set's mapping.
func (set *Set) quoteMappedField(field *reflect.StructField) (string, error) {
	if set.err != nil {
		return "", set.err
	}

	column, err := set.mapping.ColumnOf(*field)
	if err != nil {
		return "", err
	}

	return set.quoteName(column)
}

// quoteTable validates and quotes a table belonging to this set.
func (set *Set) quoteTable(name contracts.TableName) (string, error) {
	if set.err != nil {
		return "", set.err
	}

	return set.quoteQualifiedTable(name)
}

// setError preserves the earliest error for callers to inspect with Err.
func (set *Set) setError(err error) {
	if set.err == nil {
		set.err = err
	}
}

// expressionError records a build error and returns an invalid expression.
func expressionError(set *Set, err error) contracts.Expression {
	set.setError(err)

	return contracts.Expression{}
}

// newExpression associates generated SQL with this set's expression owner.
func (set *Set) newExpression(query string) contracts.Expression {
	return contracts.NewExpression(set.owner, query)
}
