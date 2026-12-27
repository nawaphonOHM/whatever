package expr

import (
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
	s.bindMetadata(metadata.TableName(), metadata.Mapping())
}

func (s *Set) initializeArguments() {
	if s.cond.Args == nil {
		s.cond.Args = &sqlbuilder.Args{Flavor: s.dialect.Flavor()}
	}
	s.cond.Args.Flavor = s.dialect.Flavor()
}

func (s *Set) bindMetadata(name string, mapping *fieldmap.Mapping) {
	if err := validateTableName(name); err != nil {
		s.setError(err)
		return
	}
	if !hasMappedFields(mapping) {
		s.setError(contracts.ErrInvalidInstance)
		return
	}
	s.tableName = name
	s.mapping = mapping
}

func hasMappedFields(mapping *fieldmap.Mapping) bool {
	return mapping != nil && mapping.Len() > 0
}

func validateTableName(name string) error {
	if !expressionIdentifierPattern.MatchString(name) {
		return contracts.ErrInvalidTableName
	}
	return nil
}
