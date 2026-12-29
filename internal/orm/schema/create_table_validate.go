package schema

import "github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"

func (b *CreateTableBuilder) validate() error {
	if b.metadata == nil {
		return contracts.ErrInvalidInstance
	}
	if b.dialect == nil {
		return contracts.ErrInvalidDialect
	}
	return nil
}
