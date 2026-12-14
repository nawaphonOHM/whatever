package expr

import (
	"reflect"
	"regexp"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

func (s *Set) Like1(left string, right *regexp.Regexp) contracts.Expression {
	return s.regexName(left, right, false)
}

func (s *Set) Like2(left *reflect.StructField, right *regexp.Regexp) contracts.Expression {
	return s.regexField(left, right, false)
}

func (s *Set) NotLike1(left string, right *regexp.Regexp) contracts.Expression {
	return s.regexName(left, right, true)
}

func (s *Set) NotLike2(left *reflect.StructField, right *regexp.Regexp) contracts.Expression {
	return s.regexField(left, right, true)
}

func (s *Set) regexName(name string, pattern *regexp.Regexp, negate bool) contracts.Expression {
	left, err := s.quoteName(name)
	return s.regexExpression(left, pattern, negate, err)
}

func (s *Set) regexField(field *reflect.StructField, pattern *regexp.Regexp, negate bool) contracts.Expression {
	left, err := s.quoteField(field)
	return s.regexExpression(left, pattern, negate, err)
}

func (s *Set) regexExpression(left string, pattern *regexp.Regexp, negate bool, err error) contracts.Expression {
	if err != nil {
		return expressionError(s, err)
	}
	if pattern == nil {
		return expressionError(s, contracts.ErrInvalidInstance)
	}
	return contracts.Expression(left + " " + s.dialect.RegexOp(negate) + " " + s.cond.Var(pattern.String()))
}
