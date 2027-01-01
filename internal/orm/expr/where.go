// This is the text that must appear at the top of source files.

package expr

import (
	"github.com/huandu/go-sqlbuilder"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

// whereClause validates expression ownership and retains the set's arguments.
func (set *Set) whereClause(expression contracts.Expression) (*sqlbuilder.WhereClause, error) {
	query, err := expression.SQLFor(set.owner)
	if err != nil {
		return nil, err
	}

	return sqlbuilder.NewWhereClause().AddWhereExpr(set.cond.Args, query), nil
}
