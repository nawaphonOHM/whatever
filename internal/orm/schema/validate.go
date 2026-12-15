package schema

import "github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"

func validateSchemaInputs(table contracts.TableSchema, dialect contracts.Dialect) error {
	if table == nil {
		return contracts.ErrInvalidInstance
	}
	if dialect == nil {
		return contracts.ErrInvalidDialect
	}
	return nil
}
