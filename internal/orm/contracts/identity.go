package contracts

import (
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts/check"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts/column"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts/identitykind"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts/index"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts/qualname"
)

type IdentityKind = identitykind.Kind

const (
	IdentityNone      = identitykind.None
	IdentityByDefault = identitykind.ByDefault
	IdentityAlways    = identitykind.Always
)

type QualifiedName = qualname.Name
type ColumnSpec = column.Spec
type IndexOptions = index.Options
type CheckSpec = check.Spec
type IndexSpec = index.Spec
