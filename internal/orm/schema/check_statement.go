package schema

import (
	"github.com/huandu/go-sqlbuilder"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

func AddCheckConstraintSQL(metadata contracts.TableSchema, check contracts.CheckSpec,
	flavor sqlbuilder.Flavor,
) string {
	return "ALTER TABLE " + quoteQualifiedName(flavor, metadata.QualifiedName()) +
		" ADD CONSTRAINT " + flavor.Quote(check.Name) + " CHECK (" + check.Expr + ")"
}
