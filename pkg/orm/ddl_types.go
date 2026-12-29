package orm

import (
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/ddl"
)

type DDLMode = contracts.DDLMode
type DDLSession = ddl.Session
type Provider = contracts.Provider
type TableSchema = contracts.TableSchema

const (
	DDLNone       = contracts.DDLNone
	DDLValidate   = contracts.DDLValidate
	DDLUpdate     = contracts.DDLUpdate
	DDLCreate     = contracts.DDLCreate
	DDLCreateDrop = contracts.DDLCreateDrop
)
