package contracts

import "errors"

var (
	ErrNotFound             = errors.New("orm row not found")
	ErrUnknownFunction      = errors.New("orm unknown named function")
	ErrUnknownField         = errors.New("orm unknown field")
	ErrNoPrimaryKey         = errors.New("orm primary key is required")
	ErrMissingDBTag         = errors.New("orm db tag is required")
	ErrNotStructPointer     = errors.New("orm type must be a pointer to a struct")
	ErrCheckFailed          = errors.New("orm table check failed")
	ErrUnsupportedType      = errors.New("orm unsupported field type")
	ErrUnexportedField      = errors.New("orm field is not exported")
	ErrInvalidDBTag         = errors.New("orm db tag is not a valid column identifier")
	ErrIgnoredField         = errors.New("orm field is excluded by db tag")
	ErrInvalidStructType    = errors.New("orm value must be a struct or pointer to struct")
	ErrInvalidInstance      = errors.New("orm instance is nil or invalid")
	ErrDuplicateColumn      = errors.New("orm duplicate db column")
	ErrEmptyIndex           = errors.New("orm index requires a name and at least one field")
	ErrMissingTableName     = errors.New("orm table name is required")
	ErrInvalidTableName     = errors.New("orm table name is not a valid identifier")
	ErrInvalidDialect       = errors.New("orm dialect is required")
	ErrNoRows               = errors.New("orm statement returned no rows")
	ErrInvalidReadBatchSize = errors.New("orm read batch size must be a positive byte size")
	ErrNilBatchHandler      = errors.New("orm read batch handler is required")
	ErrNilTransactor        = errors.New("orm transactor is required")
	ErrNilTransactionFunc   = errors.New("orm transaction callback is required")
)
