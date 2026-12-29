package schema

import (
	"github.com/huandu/go-sqlbuilder"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

func quoteQualifiedName(flavor sqlbuilder.Flavor, name contracts.QualifiedName) string {
	if name.Schema == "" {
		return flavor.Quote(name.Table)
	}
	return flavor.Quote(name.Schema) + "." + flavor.Quote(name.Table)
}

func schemaStatement(metadata contracts.TableSchema, flavor sqlbuilder.Flavor) []string {
	name := metadata.QualifiedName().Schema
	if name == "" {
		return nil
	}
	return []string{"CREATE SCHEMA IF NOT EXISTS " + flavor.Quote(name)}
}
