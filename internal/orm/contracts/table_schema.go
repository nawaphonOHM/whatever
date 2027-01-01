// This is the text that must appear at the top of source files.

package contracts

import (
	"reflect"
)

type (
	// TableSchema exposes the validated schema metadata needed for DDL.
	TableSchema interface {
		// TableName returns the validated database table identifier.
		TableName() string
		// QualifiedName returns separately validated schema and table identifiers.
		QualifiedName() QualifiedName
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
		// PrimaryKeys returns all primary-key fields in declaration order.
		PrimaryKeys() []reflect.StructField
		// PrimaryKeyName returns an optional database constraint name.
		PrimaryKeyName() string
		// ColumnSpec returns the explicit SQL options for a mapped field index.
		ColumnSpec(int) ColumnSpec
		// CheckConstraints returns named SQL CHECK constraints.
		CheckConstraints() []CheckSpec
		// IndexSpecs returns the declared index definitions.
		IndexSpecs() []IndexSpec
		// Comment returns the optional table comment.
		Comment() string
		// PrimaryKeyComment returns the optional primary-key constraint comment.
		PrimaryKeyComment() string
		// NotNullFields returns fields declared as not nullable.
		NotNullFields() []reflect.StructField
		// UniqueKeys returns the declared named unique keys.
		UniqueKeys() map[IndexName][]reflect.StructField
		// Indexes returns the declared named non-unique indexes.
		Indexes() map[IndexName][]reflect.StructField
	}
)
