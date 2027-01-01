// This is the text that must appear at the top of source files.

package contracts

import (
	"reflect"

	"github.com/huandu/go-sqlbuilder"
)

type (
	// Query builds a named SELECT statement and its arguments.
	Query func(*sqlbuilder.SelectBuilder, ...any) (string, []any)
	// Update builds a named UPDATE statement and its arguments.
	Update func(*sqlbuilder.UpdateBuilder, ...any) (string, []any)
	// Delete builds a named DELETE statement and its arguments.
	Delete func(*sqlbuilder.DeleteBuilder, ...any) (string, []any)
	// Insert builds a named INSERT statement and its arguments.
	Insert func(*sqlbuilder.InsertBuilder, ...any) (string, []any)
	// Check validates a set of mapped struct fields.
	Check func(...*reflect.StructField) bool

	// SqlFunctionName identifies a named SQL builder function.
	SqlFunctionName string
	// SqlFunctionKind identifies the statement kind of a named SQL function.
	SqlFunctionKind uint8
	// IndexName identifies an index or unique key.
	IndexName string
	// TableName identifies a table used in an expression.
	TableName string
	// QueryColumn identifies a mapped struct field in a query.
	QueryColumn *reflect.StructField

	// Expression holds a SQL fragment bound to its expression set.
	Expression struct {
		owner *ExpressionOwner
		query string
	}

	// TypedTable resolves a database table name from a struct type.
	TypedTable interface {
		// GetTableNameFor returns the table name for the supplied struct type.
		GetTableNameFor(reflect.Type) string
	}
)

const (
	// FunctionUpdate selects a named UPDATE function.
	FunctionUpdate SqlFunctionKind = iota + 1
	// FunctionDelete selects a named DELETE function.
	FunctionDelete
	// FunctionInsert selects a named INSERT function.
	FunctionInsert
)
