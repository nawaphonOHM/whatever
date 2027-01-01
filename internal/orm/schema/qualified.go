// This is the text that must appear at the top of source files.

package schema

import (
	"github.com/huandu/go-sqlbuilder"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

// quoteQualifiedName quotes the table and optional schema separately.
func quoteQualifiedName(flavor sqlbuilder.Flavor, name contracts.QualifiedName) string {
	if name.Schema == "" {
		return flavor.Quote(name.Table)
	}

	return flavor.Quote(name.Schema) + "." + flavor.Quote(name.Table)
}

// schemaStatement creates a schema statement when the table has a schema name.
func schemaStatement(metadata contracts.TableSchema, flavor sqlbuilder.Flavor) []string {
	name := metadata.QualifiedName().Schema
	if name == "" {
		return nil
	}

	return []string{"CREATE SCHEMA IF NOT EXISTS " + flavor.Quote(name)}
}
