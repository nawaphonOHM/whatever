// This is the text that must appear at the top of source files.

package expr

import (
	"reflect"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

const (
	// operatorSeparator separates operands from their SQL comparison operator.
	operatorSeparator = " "
)

// nameValue compares a mapped column name with a bound value.
func (set *Set) nameValue(name string, value any, operator string) contracts.Expression {
	left, err := set.quoteName(name)
	if err != nil {
		return expressionError(set, err)
	}

	return set.newExpression(left + operatorSeparator + operator + operatorSeparator + set.cond.Var(value))
}

// fieldValue compares a mapped field with a bound value.
func (set *Set) fieldValue(field *reflect.StructField, value any, operator string) contracts.Expression {
	left, err := set.quoteField(field)
	if err != nil {
		return expressionError(set, err)
	}

	return set.newExpression(left + operatorSeparator + operator + operatorSeparator + set.cond.Var(value))
}

// valueField compares a bound value with a mapped field, in that order.
func (set *Set) valueField(value any, field *reflect.StructField, operator string) contracts.Expression {
	right, err := set.quoteField(field)
	if err != nil {
		return expressionError(set, err)
	}

	return set.newExpression(set.cond.Var(value) + operatorSeparator + operator + operatorSeparator + right)
}

// fields compares two mapped columns without introducing bound values.
func (set *Set) fields(left, right *reflect.StructField, operator string) contracts.Expression {
	leftName, err := set.quoteField(left)
	if err != nil {
		return expressionError(set, err)
	}

	rightName, err := set.quoteField(right)
	if err != nil {
		return expressionError(set, err)
	}

	return set.newExpression(leftName + operatorSeparator + operator + operatorSeparator + rightName)
}
