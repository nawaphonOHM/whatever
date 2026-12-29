package contracts

type ExpressionOwner struct{ _ byte }

func NewExpressionOwner() *ExpressionOwner {
	return &ExpressionOwner{}
}

func NewExpression(owner *ExpressionOwner, query string) Expression {
	return Expression{owner: owner, query: query}
}

func (e Expression) SQLFor(owner *ExpressionOwner) (string, error) {
	if invalidExpression(e) {
		return "", ErrInvalidExpression
	}
	if foreignExpression(e, owner) {
		return "", ErrForeignExpression
	}
	return e.query, nil
}

func invalidExpression(expression Expression) bool {
	return expression.owner == nil || expression.query == ""
}

func foreignExpression(expression Expression, owner *ExpressionOwner) bool {
	return owner == nil || expression.owner != owner
}
