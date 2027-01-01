// This is the text that must appear at the top of source files.

package contracts

import (
	"reflect"

	"github.com/huandu/go-sqlbuilder"
)

type (
	// Dialect describes provider-specific SQL generation and type handling.
	Dialect interface {
		// Flavor returns the SQL builder flavor used by this dialect.
		Flavor() sqlbuilder.Flavor
		// ColumnType maps a Go type and primary-key flag to its database column type.
		ColumnType(goType reflect.Type, primaryKey bool) (string, error)
		// RegexOp returns the regular-expression operator, optionally negated.
		RegexOp(bool) string
		// IdentityClause returns the SQL clause for an identity generation mode.
		IdentityClause(IdentityKind) string
		// NormalizeType normalizes a provider-specific type name for DDL comparison.
		NormalizeType(string) string
		// QuoteLiteral quotes trusted SQL string data such as comments.
		QuoteLiteral(string) string
	}
)
