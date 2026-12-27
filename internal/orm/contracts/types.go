package contracts

import (
	"reflect"

	"github.com/huandu/go-sqlbuilder"
)

type Query func(*sqlbuilder.SelectBuilder, ...any) (string, []any)
type Update func(*sqlbuilder.UpdateBuilder, ...any) (string, []any)
type Delete func(*sqlbuilder.DeleteBuilder, ...any) (string, []any)
type Insert func(*sqlbuilder.InsertBuilder, ...any) (string, []any)
type Check func(...*reflect.StructField) bool

type SqlFunctionName string
type SqlFunctionKind uint8
type IndexName string
type TableName string
type QueryColumn *reflect.StructField

type Expression struct {
	owner *ExpressionOwner
	query string
}

const (
	FunctionUpdate SqlFunctionKind = iota + 1
	FunctionDelete
	FunctionInsert
)

type TypedTable interface {
	// GetTableNameFor returns the table name for the supplied struct type.
	GetTableNameFor(reflect.Type) string
}
