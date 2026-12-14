package expr

import (
	"reflect"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

const operatorSeparator = " "

func (s *Set) nameValue(name string, value any, operator string) contracts.Expression {
	left, err := s.quoteName(name)
	if err != nil {
		return expressionError(s, err)
	}
	return contracts.Expression(left + operatorSeparator + operator + operatorSeparator + s.cond.Var(value))
}

func (s *Set) fieldValue(field *reflect.StructField, value any, operator string) contracts.Expression {
	left, err := s.quoteField(field)
	if err != nil {
		return expressionError(s, err)
	}
	return contracts.Expression(left + operatorSeparator + operator + operatorSeparator + s.cond.Var(value))
}

func (s *Set) valueField(value any, field *reflect.StructField, operator string) contracts.Expression {
	right, err := s.quoteField(field)
	if err != nil {
		return expressionError(s, err)
	}
	return contracts.Expression(s.cond.Var(value) + operatorSeparator + operator + operatorSeparator + right)
}

func (s *Set) fields(left, right *reflect.StructField, operator string) contracts.Expression {
	leftName, err := s.quoteField(left)
	if err != nil {
		return expressionError(s, err)
	}
	rightName, err := s.quoteField(right)
	if err != nil {
		return expressionError(s, err)
	}
	return contracts.Expression(leftName + operatorSeparator + operator + operatorSeparator + rightName)
}
