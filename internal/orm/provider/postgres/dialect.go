package postgres

import (
	"fmt"
	"reflect"
	"time"

	"github.com/google/uuid"
	"github.com/huandu/go-sqlbuilder"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

var postgresColumnTypes = map[reflect.Kind]string{
	reflect.Bool: "BOOLEAN", reflect.Int: "BIGINT", reflect.Int8: "SMALLINT",
	reflect.Int16: "SMALLINT", reflect.Int32: "INTEGER", reflect.Int64: "BIGINT",
	reflect.Float32: "REAL", reflect.Float64: "DOUBLE PRECISION", reflect.String: "TEXT",
}

var postgresSpecialTypes = map[reflect.Type]string{
	reflect.TypeFor[time.Time](): "TIMESTAMPTZ",
	reflect.TypeFor[uuid.UUID](): "UUID",
	reflect.TypeFor[[]byte]():    "BYTEA",
}

var postgresRegexOperators = map[bool]string{false: "~", true: "!~"}
var postgresColumnTypeResolvers = map[bool]func(reflect.Type) (string, error){
	false: postgresColumnType,
	true:  postgresPrimaryKeyType,
}

type Dialect struct{}

func (Dialect) Flavor() sqlbuilder.Flavor { return sqlbuilder.PostgreSQL }
func (Dialect) RegexOp(negate bool) string {
	return postgresRegexOperators[negate]
}

func (Dialect) ColumnType(t reflect.Type, primaryKey bool) (string, error) {
	return postgresColumnTypeResolvers[primaryKey](indirectType(t))
}

func postgresColumnType(typeOf reflect.Type) (string, error) {
	if name := postgresTypeName(typeOf); name != "" {
		return name, nil
	}
	return "", fmt.Errorf("%w: %v", contracts.ErrUnsupportedType, typeOf)
}

func indirectType(t reflect.Type) reflect.Type {
	current := t
	for current != nil && current.Kind() == reflect.Pointer {
		current = current.Elem()
	}
	return current
}

func postgresPrimaryKeyType(typeOf reflect.Type) (string, error) {
	return postgresColumnType(typeOf)
}

func postgresTypeName(t reflect.Type) string {
	if t == nil {
		return ""
	}
	if name, ok := postgresSpecialTypes[t]; ok {
		return name
	}
	return postgresColumnTypes[t.Kind()]
}
