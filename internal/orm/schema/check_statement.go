// This is the text that must appear at the top of source files.

package schema

import (
	"github.com/huandu/go-sqlbuilder"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

// AddCheckConstraintSQL renders a named check constraint for the qualified table.
// The check expression must be a trusted developer-supplied SQL fragment.
func AddCheckConstraintSQL(metadata contracts.TableSchema, check contracts.CheckSpec,
	flavor sqlbuilder.Flavor,
) string {
	return "ALTER TABLE " + quoteQualifiedName(flavor, metadata.QualifiedName()) +
		" ADD CONSTRAINT " + flavor.Quote(check.Name) + " CHECK (" + check.Expr + ")"
}
