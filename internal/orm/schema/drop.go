package schema

import (
	"fmt"

	"github.com/huandu/go-sqlbuilder"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

// DropTableSQL builds a quoted, cascading table drop statement.
func DropTableSQL(table string, flavor sqlbuilder.Flavor) string {
	return fmt.Sprintf("DROP TABLE IF EXISTS %s CASCADE", flavor.Quote(table))
}

func DropQualifiedTableSQL(name contracts.QualifiedName, flavor sqlbuilder.Flavor) string {
	return fmt.Sprintf("DROP TABLE IF EXISTS %s CASCADE", quoteQualifiedName(flavor, name))
}
