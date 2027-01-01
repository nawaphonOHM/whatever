// This is the text that must appear at the top of source files.

package expr

import (
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

// And combines expressions owned by this set with SQL AND.
func (set *Set) And(expressions ...contracts.Expression) contracts.Expression {
	return set.combineExpressions(expressions, set.cond.And)
}

// Or combines expressions owned by this set with SQL OR.
func (set *Set) Or(expressions ...contracts.Expression) contracts.Expression {
	return set.combineExpressions(expressions, set.cond.Or)
}

// combineExpressions validates expression ownership before applying the combiner.
func (set *Set) combineExpressions(
	expressions []contracts.Expression,
	combine func(...string) string,
) contracts.Expression {

	if set.err != nil {
		return contracts.Expression{}
	}

	queries, err := set.expressionQueries(expressions)
	if err != nil {
		set.setError(err)

		return contracts.Expression{}
	}

	return set.newExpression(combine(queries...))
}

// expressionQueries rejects an empty combination and resolves the remaining SQL.
func (set *Set) expressionQueries(expressions []contracts.Expression) ([]string, error) {
	if len(expressions) == 0 {
		return nil, contracts.ErrInvalidExpression
	}

	return set.buildExpressionQueries(expressions)
}

// buildExpressionQueries resolves SQL only for expressions owned by this set.
func (set *Set) buildExpressionQueries(expressions []contracts.Expression) ([]string, error) {
	queries := make([]string, 0, len(expressions))
	for _, expression := range expressions {
		query, err := expression.SQLFor(set.owner)
		if err != nil {
			return nil, err
		}

		queries = append(queries, query)
	}

	return queries, nil
}
