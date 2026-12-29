package expr

import (
	"strings"

	"github.com/huandu/go-sqlbuilder"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

func (s *Set) quoteQualifiedTable(name contracts.TableName) (string, error) {
	if string(name) != qualifiedTableName(s.tableName) {
		return "", contracts.ErrUnknownTable
	}
	return quoteQualifiedTable(s.dialect.Flavor(), s.tableName), nil
}

func qualifiedTableName(name contracts.QualifiedName) string {
	if name.Schema == "" {
		return name.Table
	}
	return strings.Join([]string{name.Schema, name.Table}, ".")
}

func quoteQualifiedTable(flavor sqlbuilder.Flavor, name contracts.QualifiedName) string {
	if name.Schema == "" {
		return flavor.Quote(name.Table)
	}
	return flavor.Quote(name.Schema) + "." + flavor.Quote(name.Table)
}
