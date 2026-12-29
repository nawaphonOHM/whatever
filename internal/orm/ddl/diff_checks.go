package ddl

import (
	"github.com/nawaphonOHM/whatever/v3/internal/orm/catalog"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/schema"
)

func diffChecks(table contracts.TableSchema, info *catalog.TableInfo, dialect contracts.Dialect) []drift {
	actual := checkNameSet(info.Checks)
	var drifts []drift
	for _, check := range table.CheckConstraints() {
		if _, ok := actual[check.Name]; ok {
			continue
		}
		drifts = append(drifts, missingCheckDrift(table, check, dialect))
	}
	return drifts
}

func checkNameSet(checks []catalog.CheckInfo) map[string]struct{} {
	actual := make(map[string]struct{}, len(checks))
	for _, check := range checks {
		actual[check.Name] = struct{}{}
	}
	return actual
}

func missingCheckDrift(table contracts.TableSchema, check contracts.CheckSpec, dialect contracts.Dialect) drift {
	return drift{
		kind: driftMissingCheck, table: table.TableName(), constraint: check.Name,
		comparison: driftComparison("present", "missing"), validate: true, fixable: true,
		statement: schema.AddCheckConstraintSQL(table, check, dialect.Flavor()),
	}
}
