// This is the text that must appear at the top of source files.

package contracts

import (
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts/check"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts/column"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts/identitykind"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts/index"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts/qualname"
)

type (
	// IdentityKind identifies a column's identity generation mode.
	IdentityKind = identitykind.Kind
	// QualifiedName holds the schema and table components of a table name.
	QualifiedName = qualname.Name
	// ColumnSpec describes SQL options for a column.
	ColumnSpec = column.Spec
	// IndexOptions describes the method, predicate, and uniqueness of an index.
	IndexOptions = index.Options
	// CheckSpec describes a named SQL CHECK constraint.
	CheckSpec = check.Spec
	// IndexSpec describes a named index over mapped fields.
	IndexSpec = index.Spec
)

const (
	// IdentityNone disables identity generation.
	IdentityNone = identitykind.None
	// IdentityByDefault generates values when none is supplied.
	IdentityByDefault = identitykind.ByDefault
	// IdentityAlways uses the database's always-generated identity mode.
	IdentityAlways = identitykind.Always
)
