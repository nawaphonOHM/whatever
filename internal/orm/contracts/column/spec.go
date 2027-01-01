// This is the text that must appear at the top of source files.

// Package column defines database column options.
package column

import (
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts/identitykind"
)

type (
	// Spec describes SQL type, default, comment, and identity options for a column.
	Spec struct {
		TypeOverride string
		Default      string
		Comment      string
		Identity     identitykind.Kind
	}
)
