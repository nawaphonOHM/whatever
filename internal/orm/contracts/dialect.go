package contracts

import (
	"reflect"

	"github.com/huandu/go-sqlbuilder"
)

type Dialect interface {
	// Flavor returns the SQL builder flavor used by this dialect.
	Flavor() sqlbuilder.Flavor
	// ColumnType maps a Go type to its database column type.
	ColumnType(reflect.Type, bool) (string, error)
	// RegexOp returns the regular-expression operator, optionally negated.
	RegexOp(bool) string
}
