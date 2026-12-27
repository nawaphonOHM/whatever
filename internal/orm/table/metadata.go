package table

import (
	"reflect"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/fieldmap"
)

type Metadata[T contracts.TypedTable] struct {
	instance   T
	uniqueKeys map[contracts.IndexName][]reflect.StructField
	indexes    map[contracts.IndexName][]reflect.StructField
	named      map[contracts.SqlFunctionName]namedFunctions
	mapping    *fieldmap.Mapping
	derived    *metadataDetails
}

type metadataDetails struct {
	tableName          string
	notNulls           []reflect.StructField
	checks             []contracts.Check
	identityPrimaryKey bool
	primaryKeyIndex    int
}

type resolvedMetadata struct {
	notNulls   []reflect.StructField
	uniqueKeys map[contracts.IndexName][]reflect.StructField
	indexes    map[contracts.IndexName][]reflect.StructField
	primaryKey reflect.StructField
}

func makeMetadata[T contracts.TypedTable](
	builder *Builder[T], input buildInput, resolved resolvedMetadata,
) (*Metadata[T], error) {
	primaryKeyIndex, err := input.mapping.FieldIndex(resolved.primaryKey)
	if err != nil {
		return nil, err
	}
	return &Metadata[T]{
		instance:   builder.instance,
		uniqueKeys: cloneFieldMap(resolved.uniqueKeys), indexes: cloneFieldMap(resolved.indexes),
		named: cloneMap(builder.named), mapping: input.mapping,
		derived: &metadataDetails{
			notNulls:  cloneStructFields(resolved.notNulls),
			checks:    append([]contracts.Check(nil), builder.checks...),
			tableName: input.tableName, primaryKeyIndex: primaryKeyIndex,
			identityPrimaryKey: isIntegerPrimaryKey(resolved.primaryKey),
		},
	}, nil
}

func (m *Metadata[T]) TableName() string { return m.derived.tableName }
func (m *Metadata[T]) Instance() T       { return m.instance }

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

func (m *Metadata[T]) PrimaryKey() reflect.StructField {
	return m.mapping.FieldAt(m.derived.primaryKeyIndex)
}

func (m *Metadata[T]) PrimaryKeyIndex() int { return m.derived.primaryKeyIndex }

func (m *Metadata[T]) NotNullFields() []reflect.StructField {
	return cloneStructFields(m.derived.notNulls)
}

func (m *Metadata[T]) Checks() []contracts.Check {
	return append([]contracts.Check(nil), m.derived.checks...)
}

func (m *Metadata[T]) Mapping() *fieldmap.Mapping { return m.mapping }

func (m *Metadata[T]) PrimaryKeyColumn() string { return m.mapping.ColumnAt(m.derived.primaryKeyIndex) }

func (m *Metadata[T]) IdentityPrimaryKey() bool { return m.derived.identityPrimaryKey }

func isIntegerPrimaryKey(field reflect.StructField) bool {
	return field.Type.Kind() >= reflect.Int && field.Type.Kind() <= reflect.Int64
}
