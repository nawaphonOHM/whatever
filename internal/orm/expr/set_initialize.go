package expr

import (
	"reflect"

	"github.com/huandu/go-sqlbuilder"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/fieldmap"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/table"
)

func initializeSet[T contracts.TypedTable](s *Set, metadata *table.Metadata[T]) {
	if s.dialect == nil {
		s.setError(contracts.ErrInvalidDialect)
		return
	}
	s.initializeArguments()
	if metadata == nil {
		s.setError(contracts.ErrInvalidInstance)
		return
	}
	s.bindMetadata(metadata.TableName(), metadata.Fields())
}

func (s *Set) initializeArguments() {
	if s.cond.Args == nil {
		s.cond.Args = &sqlbuilder.Args{Flavor: s.dialect.Flavor()}
	}
	s.cond.Args.Flavor = s.dialect.Flavor()
}

func (s *Set) bindMetadata(name string, fields []reflect.StructField) {
	if err := validateTableName(name); err != nil {
		s.setError(err)
		return
	}
	if len(fields) == 0 {
		s.setError(contracts.ErrInvalidInstance)
		return
	}
	s.tableName = name
	s.addColumns(fields)
}

func validateTableName(name string) error {
	if !expressionIdentifierPattern.MatchString(name) {
		return contracts.ErrInvalidTableName
	}
	return nil
}

func (s *Set) addColumns(fields []reflect.StructField) {
	for _, field := range fields {
		column, err := fieldmap.Column(field)
		if err != nil {
			s.setError(err)
			return
		}
		s.columns[column] = struct{}{}
	}
}
