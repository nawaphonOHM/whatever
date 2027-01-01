// This is the text that must appear at the top of source files.

package expr

import (
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

// validateColumn checks both identifier syntax and membership in the mapping.
func (set *Set) validateColumn(name string) error {
	if !expressionIdentifierPattern.MatchString(name) {
		return contracts.ErrInvalidDBTag
	}

	if !set.mapping.HasColumn(name) {
		return contracts.ErrUnknownField
	}

	return nil
}
