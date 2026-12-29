package expr

import "github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"

func (s *Set) And(expressions ...contracts.Expression) contracts.Expression {
	return s.combineExpressions(expressions, s.cond.And)
}

func (s *Set) Or(expressions ...contracts.Expression) contracts.Expression {
	return s.combineExpressions(expressions, s.cond.Or)
}

func (s *Set) combineExpressions(
	expressions []contracts.Expression,
	combine func(...string) string,
) contracts.Expression {
	if s.err != nil {
		return contracts.Expression{}
	}
	queries, err := s.expressionQueries(expressions)
	if err != nil {
		s.setError(err)
		return contracts.Expression{}
	}
	return s.newExpression(combine(queries...))
}

func (s *Set) expressionQueries(expressions []contracts.Expression) ([]string, error) {
	if len(expressions) == 0 {
		return nil, contracts.ErrInvalidExpression
	}
	return s.buildExpressionQueries(expressions)
}

func (s *Set) buildExpressionQueries(expressions []contracts.Expression) ([]string, error) {
	queries := make([]string, 0, len(expressions))
	for _, expression := range expressions {
		query, err := expression.SQLFor(s.owner)
		if err != nil {
			return nil, err
		}
		queries = append(queries, query)
	}
	return queries, nil
}
