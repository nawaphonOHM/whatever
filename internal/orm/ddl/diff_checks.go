// This is the text that must appear at the top of source files.

package ddl

import (
	"github.com/nawaphonOHM/whatever/v3/internal/orm/catalog"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/schema"
)

// diffChecks reports declared check constraints that are absent from the catalog.
func diffChecks(table contracts.TableSchema, info *catalog.TableInfo, dialect contracts.Dialect) []drift {
	actual := checkNameSet(info.Checks)

	var drifts []drift

	checks := table.CheckConstraints()
	for index := range checks {
		if _, ok := actual[checks[index].Name]; ok {
			continue
		}

		drifts = append(drifts, missingCheckDrift(table, checks[index], dialect))
	}

	return drifts
}

// checkNameSet indexes inspected checks by their names.
func checkNameSet(checks []catalog.CheckInfo) map[string]struct{} {
	actual := make(map[string]struct{}, len(checks))
	for index := range checks {
		actual[checks[index].Name] = struct{}{}
	}

	return actual
}

// missingCheckDrift describes a missing check and its creation statement.
func missingCheckDrift(table contracts.TableSchema, check contracts.CheckSpec, dialect contracts.Dialect) drift {
	return drift{
		kind: driftMissingCheck, table: table.TableName(), constraint: check.Name,
		comparison: driftComparison("present", "missing"), validate: true, fixable: true,
		statement: schema.AddCheckConstraintSQL(table, check, dialect.Flavor()),
	}
}
