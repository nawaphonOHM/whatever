package expr

import (
	"reflect"
	"regexp"

	"github.com/huandu/go-sqlbuilder"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/fieldmap"
)

var expressionIdentifierPattern = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

type Set struct {
	cond    *sqlbuilder.Cond
	dialect contracts.Dialect
	err     error
}

func NewSet(cond *sqlbuilder.Cond, dialect contracts.Dialect) *Set {
	set := &Set{cond: ensureCondition(cond), dialect: dialect}
	if dialect == nil {
		set.err = contracts.ErrInvalidDialect
		return set
	}
	if set.cond.Args == nil {
		set.cond.Args = &sqlbuilder.Args{Flavor: dialect.Flavor()}
	}
	set.cond.Args.Flavor = dialect.Flavor()
	return set
}

func ensureCondition(condition *sqlbuilder.Cond) *sqlbuilder.Cond {
	if condition == nil {
		return sqlbuilder.NewCond()
	}
	return condition
}

func (s *Set) Err() error { return s.err }

func (s *Set) quoteName(name string) (string, error) {
	if s.err != nil {
		return "", s.err
	}
	if !expressionIdentifierPattern.MatchString(name) {
		return "", contracts.ErrInvalidDBTag
	}
	return s.dialect.Flavor().Quote(name), nil
}

func (s *Set) quoteField(field *reflect.StructField) (string, error) {
	if field == nil {
		return "", contracts.ErrUnknownField
	}
	column, err := fieldmap.Column(*field)
	if err != nil {
		return "", err
	}
	return s.quoteName(column)
}

func (s *Set) setError(err error) {
	if s.err == nil {
		s.err = err
	}
}

func expressionError(set *Set, err error) contracts.Expression {
	set.setError(err)
	return ""
}
