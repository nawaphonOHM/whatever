package schema

import (
	"fmt"

	"github.com/huandu/go-sqlbuilder"
)

// DropTableSQL builds a quoted, cascading table drop statement.
func DropTableSQL(table string, flavor sqlbuilder.Flavor) string {
	return fmt.Sprintf("DROP TABLE IF EXISTS %s CASCADE", flavor.Quote(table))
}
