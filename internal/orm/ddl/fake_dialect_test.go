package ddl

import (
	"reflect"

	"github.com/huandu/go-sqlbuilder"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

type fakeDialect struct{}

func (fakeDialect) Flavor() sqlbuilder.Flavor { return sqlbuilder.PostgreSQL }
func (fakeDialect) RegexOp(bool) string       { return "~" }

func (fakeDialect) ColumnType(fieldType reflect.Type, isPrimaryKey bool) (string, error) {
	_ = isPrimaryKey
	typeName := map[reflect.Kind]string{reflect.Int: "INTEGER", reflect.String: "TEXT"}[fieldType.Kind()]
	if typeName == "" {
		return "", contracts.ErrUnsupportedType
	}
	return typeName, nil
}
