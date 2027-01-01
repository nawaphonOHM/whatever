// This is the text that must appear at the top of source files.

package orm

import (
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/crud"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/ddl"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/provider/postgres/config"
)

var (
	ErrNotFound              = contracts.ErrNotFound
	ErrUnknownFunction       = contracts.ErrUnknownFunction
	ErrUnknownField          = contracts.ErrUnknownField
	ErrNoPrimaryKey          = contracts.ErrNoPrimaryKey
	ErrMissingDBTag          = contracts.ErrMissingDBTag
	ErrNotStructPointer      = contracts.ErrNotStructPointer
	ErrCheckFailed           = contracts.ErrCheckFailed
	ErrUnsupportedType       = contracts.ErrUnsupportedType
	ErrUnexportedField       = contracts.ErrUnexportedField
	ErrInvalidDBTag          = contracts.ErrInvalidDBTag
	ErrEmptyIndex            = contracts.ErrEmptyIndex
	ErrMissingTableName      = contracts.ErrMissingTableName
	ErrInvalidTableName      = contracts.ErrInvalidTableName
	ErrUnknownTable          = contracts.ErrUnknownTable
	ErrInvalidExpression     = contracts.ErrInvalidExpression
	ErrForeignExpression     = contracts.ErrForeignExpression
	ErrNoRows                = contracts.ErrNoRows
	ErrInvalidReadBatchSize  = contracts.ErrInvalidReadBatchSize
	ErrNilBatchHandler       = contracts.ErrNilBatchHandler
	ErrNilTransactor         = contracts.ErrNilTransactor
	ErrNilTransactionFunc    = contracts.ErrNilTransactionFunc
	ErrEmptyPrimaryKey       = contracts.ErrEmptyPrimaryKey
	ErrInvalidIdentity       = contracts.ErrInvalidIdentity
	ErrInvalidColumnType     = contracts.ErrInvalidColumnType
	ErrInvalidColumnDefault  = contracts.ErrInvalidColumnDefault
	ErrInvalidPrimaryKey     = contracts.ErrInvalidPrimaryKey
	ErrInvalidPrimaryKeyName = contracts.ErrInvalidPrimaryKeyName
	ErrUnknownConstraint     = contracts.ErrUnknownConstraint
	ErrInvalidConstraint     = contracts.ErrInvalidConstraint
	ErrInvalidIndex          = contracts.ErrInvalidIndex
	ErrNilClient             = crud.ErrNilClient
	ErrNilMetadata           = crud.ErrNilMetadata
	ErrNilExecutor           = crud.ErrNilExecutor
	ErrNilDialect            = crud.ErrNilDialect
	ErrNoUpdatableFields     = crud.ErrNoUpdatableFields
	ErrInvalidDDLMode        = contracts.ErrInvalidDDLMode
	ErrSchemaMismatch        = ddl.ErrSchemaMismatch
	ErrNilProvider           = ddl.ErrNilProvider
	ErrNilInspector          = ddl.ErrNilInspector
	ErrNoTables              = ddl.ErrNoTables
	ErrInvalidConfig         = config.ErrNilConfig
	ErrMissingHost           = config.ErrMissingHost
	ErrInvalidPort           = config.ErrInvalidPort
	ErrInvalidSSLMode        = config.ErrInvalidSSL
	ErrInvalidPool           = config.ErrInvalidPool
	ErrInvalidTimeout        = config.ErrInvalidTime
)
