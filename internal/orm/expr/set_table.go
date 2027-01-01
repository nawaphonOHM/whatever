// This is the text that must appear at the top of source files.

package expr

import (
	"github.com/huandu/go-sqlbuilder"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

// quoteQualifiedTable accepts only the table bound to the set.
func (set *Set) quoteQualifiedTable(name contracts.TableName) (string, error) {
	if string(name) != qualifiedTableName(set.tableName) {
		return "", contracts.ErrUnknownTable
	}

	return quoteQualifiedTable(set.dialect.Flavor(), set.tableName), nil
}

// qualifiedTableName joins the optional schema and table for comparison.
func qualifiedTableName(name contracts.QualifiedName) string {
	if name.Schema == "" {
		return name.Table
	}

	return name.Schema + "." + name.Table
}

// quoteQualifiedTable quotes each identifier component separately.
func quoteQualifiedTable(flavor sqlbuilder.Flavor, name contracts.QualifiedName) string {
	if name.Schema == "" {
		return flavor.Quote(name.Table)
	}

	return flavor.Quote(name.Schema) + "." + flavor.Quote(name.Table)
}
