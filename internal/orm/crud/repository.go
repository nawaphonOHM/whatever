// This is the text that must appear at the top of source files.

package crud

import (
	"reflect"

	batchconfig "github.com/nawaphonOHM/whatever/v3/internal/orm/batch/config"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/fieldmap"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/table"
)

type (
	// Repository executes typed CRUD and registered SQL operations for a table.
	Repository[T contracts.TypedTable] struct {
		executor       contracts.Executor
		dialect        contracts.Dialect
		recordType     reflect.Type
		mapping        *fieldmap.Mapping
		metadata       *table.Metadata[T]
		readBatchBytes int64
	}
)

// NewRepository creates a repository with the default read batch size.
func NewRepository[T contracts.TypedTable](executor contracts.Executor, dialect contracts.Dialect,
	metadata *table.Metadata[T],
) (*Repository[T], error) {

	return NewRepositoryWithReadBatchSize(executor, dialect, metadata, batchconfig.DefaultReadBatchBytes)
}

// NewRepositoryWithReadBatchSize creates a repository with a positive byte limit for read batches.
func NewRepositoryWithReadBatchSize[T contracts.TypedTable](
	executor contracts.Executor, dialect contracts.Dialect, metadata *table.Metadata[T], readBatchBytes int64,
) (*Repository[T], error) {

	if readBatchBytes <= 0 {
		return nil, contracts.ErrInvalidReadBatchSize
	}

	return buildRepository(executor, dialect, metadata, readBatchBytes)
}

// buildRepository validates dependencies before constructing a repository.
func buildRepository[T contracts.TypedTable](
	executor contracts.Executor, dialect contracts.Dialect, metadata *table.Metadata[T], readBatchBytes int64,
) (*Repository[T], error) {

	err := validateDependencies(executor, dialect, metadata)
	if err != nil {
		return nil, err
	}

	return buildValidRepository(executor, dialect, metadata, readBatchBytes)
}

// buildValidRepository checks the record type and stores the validated dependencies.
func buildValidRepository[Record contracts.TypedTable](
	executor contracts.Executor, dialect contracts.Dialect, metadata *table.Metadata[Record], readBatchBytes int64,
) (*Repository[Record], error) {

	recordType, err := recordElementType(reflect.TypeFor[Record]())
	if err != nil {
		return nil, err
	}

	return &Repository[Record]{
		executor: executor, dialect: dialect, metadata: metadata, readBatchBytes: readBatchBytes,
		recordType: recordType, mapping: metadata.Mapping(),
	}, nil
}

// recordElementType returns the struct type behind a pointer-to-struct record type.
func recordElementType(typeOf reflect.Type) (reflect.Type, error) {
	if typeOf.Kind() != reflect.Pointer || typeOf.Elem().Kind() != reflect.Struct {
		return nil, contracts.ErrNotStructPointer
	}

	return typeOf.Elem(), nil
}

// validateDependencies checks the executor, dialect and metadata required by a repository.
func validateDependencies[T contracts.TypedTable](
	executor contracts.Executor, dialect contracts.Dialect, metadata *table.Metadata[T],
) error {

	err := validateRepositoryClient(executor, dialect)
	if err != nil {
		return err
	}

	return validateRepositoryMetadata(metadata)
}

// validateRepositoryClient rejects nil executors and dialects, including typed nil pointers.
func validateRepositoryClient(executor contracts.Executor, dialect contracts.Dialect) error {
	if isNilPointer(executor) {
		return ErrNilExecutor
	}

	if isNilPointer(dialect) {
		return ErrNilDialect
	}

	return nil
}

// validateRepositoryMetadata rejects nil table metadata.
func validateRepositoryMetadata[T contracts.TypedTable](metadata *table.Metadata[T]) error {
	if metadata == nil {
		return ErrNilMetadata
	}

	return nil
}

// isNilPointer reports whether value is nil or contains a nil pointer.
func isNilPointer(value any) bool {
	if value == nil {
		return true
	}

	ref := reflect.ValueOf(value)

	return ref.Kind() == reflect.Pointer && ref.IsNil()
}
