// Package column defines database column options.
package column

import "github.com/nawaphonOHM/whatever/v3/internal/orm/contracts/identitykind"

type Spec struct {
	TypeOverride string
	Default      string
	Comment      string
	Identity     identitykind.Kind
}
