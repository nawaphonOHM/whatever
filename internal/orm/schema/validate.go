// This is the text that must appear at the top of source files.

package schema

import (
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

// validateSchemaInputs rejects missing table metadata or a missing dialect.
func validateSchemaInputs(table contracts.TableSchema, dialect contracts.Dialect) error {
	if table == nil {
		return contracts.ErrInvalidInstance
	}

	if dialect == nil {
		return contracts.ErrInvalidDialect
	}

	return nil
}
