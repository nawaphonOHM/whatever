// This is the text that must appear at the top of source files.

package table

import (
	"reflect"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/fieldmap"
)

type (
	// Metadata holds the validated mapping and options for a typed table.
	Metadata[T contracts.TypedTable] struct {
		instance   T
		uniqueKeys map[contracts.IndexName][]reflect.StructField
		indexes    map[contracts.IndexName][]reflect.StructField
		named      map[contracts.SqlFunctionName]namedFunctions
		mapping    *fieldmap.Mapping
		derived    *metadataDetails
	}

	// metadataDetails stores the resolved schema and validation options.
	metadataDetails struct {
		qualifiedName     contracts.QualifiedName
		primaryKeyName    string
		tableName         string
		comment           string
		primaryKeyComment string
		notNulls          []reflect.StructField
		runtimeChecks     []contracts.Check
		primaryKeys       []reflect.StructField
		primaryKeyIndex   []int
		columnSpecs       []contracts.ColumnSpec
		checks            []contracts.CheckSpec
		indexSpecs        []contracts.IndexSpec
	}
)

// makeMetadata constructs metadata and copies mutable builder and resolved values.
func makeMetadata[T contracts.TypedTable](
	builder *Builder[T], input buildInput, resolved resolvedMetadata,
) (*Metadata[T], error) {
	primaryKeyIndexes, err := fieldIndexes(input.mapping, resolved.primaryKeys)
	if err != nil {
		return nil, err
	}

	return &Metadata[T]{
		instance:   builder.instance,
		uniqueKeys: cloneFieldMap(resolved.uniqueKeys), indexes: cloneFieldMap(resolved.indexes),
		named: cloneMap(builder.named), mapping: input.mapping,
		derived: &metadataDetails{
			notNulls:          cloneStructFields(resolved.notNulls),
			runtimeChecks:     append([]contracts.Check(nil), builder.checks...),
			tableName:         input.tableName,
			qualifiedName:     input.qualifiedName,
			primaryKeys:       cloneStructFields(resolved.primaryKeys),
			primaryKeyName:    builder.primaryKeyName,
			primaryKeyIndex:   primaryKeyIndexes,
			columnSpecs:       append([]contracts.ColumnSpec(nil), resolved.columnSpecs...),
			checks:            cloneCheckSpecs(resolved.checks),
			indexSpecs:        cloneIndexSpecs(resolved.indexSpecs),
			comment:           builder.comment,
			primaryKeyComment: resolved.primaryKeyComment,
		},
	}, nil
}

func (m *Metadata[T]) TableName() string { return m.derived.tableName }
func (m *Metadata[T]) Instance() T       { return m.instance }

func (m *Metadata[T]) QualifiedName() contracts.QualifiedName { return m.derived.qualifiedName }

func (m *Metadata[T]) Fields() []reflect.StructField {
	fields := make([]reflect.StructField, 0, m.mapping.Len())
	for index := range m.mapping.Len() {
		fields = append(fields, m.mapping.FieldAt(index))
	}

	return fields
}

func (m *Metadata[T]) FieldCount() int { return m.mapping.Len() }

func (m *Metadata[T]) FieldAt(index int) reflect.StructField { return m.mapping.FieldAt(index) }

func (m *Metadata[T]) ColumnOf(field reflect.StructField) (string, error) {
	return m.mapping.ColumnOf(field)
}

func (m *Metadata[T]) NotNullFields() []reflect.StructField {
	return cloneStructFields(m.derived.notNulls)
}

func (m *Metadata[T]) Checks() []contracts.Check {
	return append([]contracts.Check(nil), m.derived.runtimeChecks...)
}

func (m *Metadata[T]) Mapping() *fieldmap.Mapping { return m.mapping }

func (m *Metadata[T]) ColumnSpec(index int) contracts.ColumnSpec {
	return m.derived.columnSpecs[index]
}
