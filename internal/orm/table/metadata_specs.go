package table

import (
	"reflect"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

type resolvedMetadata struct {
	primaryKeyComment string
	notNulls          []reflect.StructField
	uniqueKeys        map[contracts.IndexName][]reflect.StructField
	indexes           map[contracts.IndexName][]reflect.StructField
	primaryKeys       []reflect.StructField
	columnSpecs       []contracts.ColumnSpec
	checks            []contracts.CheckSpec
	indexSpecs        []contracts.IndexSpec
}

func (m *Metadata[T]) CheckConstraints() []contracts.CheckSpec {
	return append([]contracts.CheckSpec(nil), m.derived.checks...)
}

func (m *Metadata[T]) IndexSpecs() []contracts.IndexSpec {
	return cloneIndexSpecs(m.derived.indexSpecs)
}

func (m *Metadata[T]) Comment() string { return m.derived.comment }

func (m *Metadata[T]) PrimaryKeyComment() string { return m.derived.primaryKeyComment }

func cloneCheckSpecs(source []contracts.CheckSpec) []contracts.CheckSpec {
	return append([]contracts.CheckSpec(nil), source...)
}

func cloneIndexSpecs(source []contracts.IndexSpec) []contracts.IndexSpec {
	cloned := make([]contracts.IndexSpec, 0, len(source))
	for _, spec := range source {
		spec.Fields = cloneStructFields(spec.Fields)
		cloned = append(cloned, spec)
	}
	return cloned
}
