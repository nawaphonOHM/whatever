package contracts

import "reflect"

// TableSchema exposes the validated schema metadata needed for DDL.
type TableSchema interface {
	// TableName returns the validated database table identifier.
	TableName() string
	// Fields returns the mapped fields in declaration order.
	Fields() []reflect.StructField
	// FieldCount returns the number of mapped fields.
	FieldCount() int
	// FieldAt returns a defensive copy of a mapped field.
	FieldAt(int) reflect.StructField
	// ColumnOf returns the mapped database column for a struct field.
	ColumnOf(reflect.StructField) (string, error)
	// PrimaryKey returns the table's primary-key field.
	PrimaryKey() reflect.StructField
	// NotNullFields returns fields declared as not nullable.
	NotNullFields() []reflect.StructField
	// UniqueKeys returns the declared named unique keys.
	UniqueKeys() map[IndexName][]reflect.StructField
	// Indexes returns the declared named non-unique indexes.
	Indexes() map[IndexName][]reflect.StructField
}
