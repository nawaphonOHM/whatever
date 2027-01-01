// This is the text that must appear at the top of source files.

package crud

import (
	"github.com/huandu/go-sqlbuilder"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

// quoteTable quotes the table name and its schema, if present, separately.
func quoteTable(flavor sqlbuilder.Flavor, name contracts.QualifiedName) string {
	if name.Schema == "" {
		return flavor.Quote(name.Table)
	}

	return flavor.Quote(name.Schema) + "." + flavor.Quote(name.Table)
}
