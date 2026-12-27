package expr

import "github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"

func (s *Set) validateColumn(name string) error {
	if !expressionIdentifierPattern.MatchString(name) {
		return contracts.ErrInvalidDBTag
	}
	if !s.mapping.HasColumn(name) {
		return contracts.ErrUnknownField
	}
	return nil
}
