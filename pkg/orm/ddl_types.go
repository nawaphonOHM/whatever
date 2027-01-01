// This is the text that must appear at the top of source files.

package orm

import (
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/ddl"
)

type (
	// DDLMode selects the schema action to perform.
	DDLMode = contracts.DDLMode
	// DDLSession tracks resources created by a schema action.
	DDLSession = ddl.Session
	// Provider supplies database services needed by schema operations.
	Provider = contracts.Provider
	// TableSchema describes a table for schema operations.
	TableSchema = contracts.TableSchema
)

const (
	// DDLNone leaves the schema unchanged.
	DDLNone = contracts.DDLNone
	// DDLValidate checks the existing schema against the supplied tables.
	DDLValidate = contracts.DDLValidate
	// DDLUpdate applies supported changes to the existing schema.
	DDLUpdate = contracts.DDLUpdate
	// DDLCreate creates the supplied tables.
	DDLCreate = contracts.DDLCreate
	// DDLCreateDrop creates tables and removes them when the session closes.
	DDLCreateDrop = contracts.DDLCreateDrop
)
