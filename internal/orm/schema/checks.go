package schema

import (
	"github.com/huandu/go-sqlbuilder"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

func defineChecks(builder *sqlbuilder.CreateTableBuilder, metadata contracts.TableSchema,
	flavor sqlbuilder.Flavor,
) error {
	for _, check := range metadata.CheckConstraints() {
		builder.Define("CONSTRAINT " + flavor.Quote(check.Name) + " CHECK (" + check.Expr + ")")
	}
	return nil
}
