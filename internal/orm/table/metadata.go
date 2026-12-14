package table

import (
	"reflect"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

type Metadata[T contracts.TypedTable] struct {
	instance   T
	uniqueKeys map[contracts.IndexName][]reflect.StructField
	indexes    map[contracts.IndexName][]reflect.StructField
	named      map[contracts.SqlFunctionName]namedFunctions
	tableName  string
	fields     []reflect.StructField
	notNulls   []reflect.StructField
	checks     []contracts.Check
	primaryKey reflect.StructField
}

type resolvedMetadata struct {
	notNulls   []reflect.StructField
	uniqueKeys map[contracts.IndexName][]reflect.StructField
	indexes    map[contracts.IndexName][]reflect.StructField
	primaryKey reflect.StructField
}

func makeMetadata[T contracts.TypedTable](
	builder *Builder[T], input buildInput, resolved resolvedMetadata,
) *Metadata[T] {
	return &Metadata[T]{
		instance: builder.instance, tableName: input.tableName, fields: cloneStructFields(input.fields),
		primaryKey: cloneStructField(resolved.primaryKey), notNulls: cloneStructFields(resolved.notNulls),
		uniqueKeys: cloneFieldMap(resolved.uniqueKeys), indexes: cloneFieldMap(resolved.indexes),
		checks: append([]contracts.Check(nil), builder.checks...), named: cloneMap(builder.named),
	}
}

func (m *Metadata[T]) TableName() string { return m.tableName }
func (m *Metadata[T]) Instance() T       { return m.instance }

func (m *Metadata[T]) Fields() []reflect.StructField {
	return cloneStructFields(m.fields)
}

func (m *Metadata[T]) PrimaryKey() reflect.StructField { return cloneStructField(m.primaryKey) }

func (m *Metadata[T]) NotNullFields() []reflect.StructField {
	return cloneStructFields(m.notNulls)
}

func (m *Metadata[T]) Checks() []contracts.Check {
	return append([]contracts.Check(nil), m.checks...)
}
