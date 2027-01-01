// This is the text that must appear at the top of source files.

package ddl

import (
	"github.com/nawaphonOHM/whatever/v3/internal/orm/catalog"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

// diffSchemaDrifts reports a mismatch when the declared schema is explicit.
func diffSchemaDrifts(table contracts.TableSchema, info *catalog.TableInfo) []drift {
	expected := table.QualifiedName().Schema
	if expected == "" || expected == info.Schema {
		return nil
	}

	return []drift{{
		kind: driftSchema, table: table.TableName(),
		comparison: driftComparison(expected, info.Schema), validate: true,
	}}
}
