package expr

import (
	"github.com/huandu/go-sqlbuilder"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

func (s *Set) whereClause(expression contracts.Expression) (*sqlbuilder.WhereClause, error) {
	query, err := expression.SQLFor(s.owner)
	if err != nil {
		return nil, err
	}
	return sqlbuilder.NewWhereClause().AddWhereExpr(s.cond.Args, query), nil
}
