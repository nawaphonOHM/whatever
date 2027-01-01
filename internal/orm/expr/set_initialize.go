// This is the text that must appear at the top of source files.

package expr

import (
	"github.com/huandu/go-sqlbuilder"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/fieldmap"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/table"
)

// initializeSet validates the dialect and binds the table metadata.
func initializeSet[T contracts.TypedTable](set *Set, metadata *table.Metadata[T]) {
	if set.dialect == nil {
		set.setError(contracts.ErrInvalidDialect)

		return
	}

	set.initializeArguments()

	if metadata == nil {
		set.setError(contracts.ErrInvalidInstance)

		return
	}

	set.bindMetadata(metadata.QualifiedName(), metadata.Mapping())
}

// initializeArguments shares the dialect flavor with the condition's arguments.
func (set *Set) initializeArguments() {
	if set.cond.Args == nil {
		set.cond.Args = &sqlbuilder.Args{Flavor: set.dialect.Flavor()}
	}

	set.cond.Args.Flavor = set.dialect.Flavor()
}

// bindMetadata checks the table name and mapping before storing them.
func (set *Set) bindMetadata(name contracts.QualifiedName, mapping *fieldmap.Mapping) {
	if !validQualifiedName(name) {
		set.setError(contracts.ErrInvalidTableName)

		return
	}

	if !hasMappedFields(mapping) {
		set.setError(contracts.ErrInvalidInstance)

		return
	}

	set.tableName = name
	set.mapping = mapping
}

// hasMappedFields reports whether the mapping contains at least one field.
func hasMappedFields(mapping *fieldmap.Mapping) bool {
	return mapping != nil && mapping.Len() > 0
}

// validQualifiedName accepts a simple table name and an optional simple schema.
func validQualifiedName(name contracts.QualifiedName) bool {
	if !expressionIdentifierPattern.MatchString(name.Table) {
		return false
	}

	return name.Schema == "" || expressionIdentifierPattern.MatchString(name.Schema)
}
