// This is the text that must appear at the top of source files.

package expr

import (
	"reflect"
	"regexp"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

// Like1 matches a named column against a bound regular expression.
func (set *Set) Like1(left string, right *regexp.Regexp) contracts.Expression {
	return set.regexName(left, right, false)
}

// Like2 matches a mapped field against a bound regular expression.
func (set *Set) Like2(left *reflect.StructField, right *regexp.Regexp) contracts.Expression {
	return set.regexField(left, right, false)
}

// NotLike1 checks that a named column does not match a bound regular expression.
func (set *Set) NotLike1(left string, right *regexp.Regexp) contracts.Expression {
	return set.regexName(left, right, true)
}

// NotLike2 checks that a mapped field does not match a bound regular expression.
func (set *Set) NotLike2(left *reflect.StructField, right *regexp.Regexp) contracts.Expression {
	return set.regexField(left, right, true)
}

// regexName resolves a column name before building a regex comparison.
func (set *Set) regexName(name string, pattern *regexp.Regexp, negate bool) contracts.Expression {
	left, err := set.quoteName(name)
	return set.regexExpression(left, pattern, negate, err)
}

// regexField resolves a mapped field before building a regex comparison.
func (set *Set) regexField(field *reflect.StructField, pattern *regexp.Regexp, negate bool) contracts.Expression {
	left, err := set.quoteField(field)
	return set.regexExpression(left, pattern, negate, err)
}

// regexExpression binds the pattern and uses the dialect's regex operator.
func (set *Set) regexExpression(left string, pattern *regexp.Regexp, negate bool, err error) contracts.Expression {
	if err != nil {
		return expressionError(set, err)
	}

	if pattern == nil {
		return expressionError(set, contracts.ErrInvalidInstance)
	}

	return set.newExpression(left + " " + set.dialect.RegexOp(negate) + " " + set.cond.Var(pattern.String()))
}
