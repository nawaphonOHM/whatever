// This is the text that must appear at the top of source files.

package contracts

type (
	// ExpressionOwner identifies the expression set that created an expression.
	ExpressionOwner struct{ _ byte }
)

// NewExpression associates a SQL fragment with its expression set.
func NewExpression(owner *ExpressionOwner, query string) Expression {
	return Expression{owner: owner, query: query}
}

// NewExpressionOwner creates a distinct identity for an expression set.
func NewExpressionOwner() *ExpressionOwner {
	return &ExpressionOwner{}
}

// SQLFor returns the SQL fragment if it is valid and belongs to owner.
func (expression Expression) SQLFor(owner *ExpressionOwner) (string, error) {
	if invalidExpression(expression) {
		return "", ErrInvalidExpression
	}

	if foreignExpression(expression, owner) {
		return "", ErrForeignExpression
	}

	return expression.query, nil
}

// invalidExpression reports whether an expression lacks an owner or SQL fragment.
func invalidExpression(expression Expression) bool {
	return expression.owner == nil || expression.query == ""
}

// foreignExpression reports whether an expression belongs to a different owner.
func foreignExpression(expression Expression, owner *ExpressionOwner) bool {
	return owner == nil || expression.owner != owner
}
