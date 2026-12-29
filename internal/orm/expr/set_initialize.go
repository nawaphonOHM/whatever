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
	s.bindMetadata(metadata.QualifiedName(), metadata.Mapping())
}

func (s *Set) initializeArguments() {
	if s.cond.Args == nil {
		s.cond.Args = &sqlbuilder.Args{Flavor: s.dialect.Flavor()}
	}
	s.cond.Args.Flavor = s.dialect.Flavor()
}

func (s *Set) bindMetadata(name contracts.QualifiedName, mapping *fieldmap.Mapping) {
	if !validQualifiedName(name) {
		s.setError(contracts.ErrInvalidTableName)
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

func validQualifiedName(name contracts.QualifiedName) bool {
	if !expressionIdentifierPattern.MatchString(name.Table) {
		return false
	}
	return name.Schema == "" || expressionIdentifierPattern.MatchString(name.Schema)
}
