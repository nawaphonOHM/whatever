// This is the text that must appear at the top of source files.

package schema

import (
	"github.com/huandu/go-sqlbuilder"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

// defineChecks adds the table's named check constraints to the create builder.
func defineChecks(builder *sqlbuilder.CreateTableBuilder, metadata contracts.TableSchema,
	flavor sqlbuilder.Flavor,
) error {
	checks := metadata.CheckConstraints()
	for index := range checks {
		builder.Define("CONSTRAINT " + flavor.Quote(checks[index].Name) + " CHECK (" + checks[index].Expr + ")")
	}

	return nil
}
