// This is the text that must appear at the top of source files.

package schema

import (
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

// validate checks that table metadata and a dialect were supplied.
func (b *CreateTableBuilder) validate() error {
	if b.metadata == nil {
		return contracts.ErrInvalidInstance
	}

	if b.dialect == nil {
		return contracts.ErrInvalidDialect
	}

	return nil
}
