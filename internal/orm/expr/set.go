package expr

import (
	"reflect"
	"regexp"

	"github.com/huandu/go-sqlbuilder"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/fieldmap"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/table"
)

var expressionIdentifierPattern = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

type Set struct {
	cond      *sqlbuilder.Cond
	mapping   *fieldmap.Mapping
	owner     *contracts.ExpressionOwner
	dialect   contracts.Dialect
	err       error
	tableName string
}

func NewSet[T contracts.TypedTable](
	metadata *table.Metadata[T], cond *sqlbuilder.Cond, dialect contracts.Dialect,
) *Set {
	set := &Set{
		cond:  ensureCondition(cond),
		owner: contracts.NewExpressionOwner(), dialect: dialect,
	}
	initializeSet(set, metadata)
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
	if err := s.validateColumn(name); err != nil {
		return "", err
	}
	return s.dialect.Flavor().Quote(name), nil
}

func (s *Set) quoteField(field *reflect.StructField) (string, error) {
	if field == nil {
		return "", contracts.ErrUnknownField
	}
	return s.quoteMappedField(field)
}

func (s *Set) quoteMappedField(field *reflect.StructField) (string, error) {
	if s.err != nil {
		return "", s.err
	}
	column, err := s.mapping.ColumnOf(*field)
	if err != nil {
		return "", err
	}
	return s.quoteName(column)
}

func (s *Set) quoteTable(name contracts.TableName) (string, error) {
	if s.err != nil {
		return "", s.err
	}
	if string(name) != s.tableName {
		return "", contracts.ErrUnknownTable
	}
	return s.dialect.Flavor().Quote(string(name)), nil
}

func (s *Set) setError(err error) {
	if s.err == nil {
		s.err = err
	}
}

func expressionError(set *Set, err error) contracts.Expression {
	set.setError(err)
	return contracts.Expression{}
}

func (s *Set) newExpression(query string) contracts.Expression {
	return contracts.NewExpression(s.owner, query)
}
