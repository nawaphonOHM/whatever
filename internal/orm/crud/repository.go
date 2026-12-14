package crud

import (
	"reflect"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/table"
)

type Repository[T contracts.TypedTable] struct {
	executor contracts.Executor
	dialect  contracts.Dialect
	metadata *table.Metadata[T]
}

func NewRepository[T contracts.TypedTable](executor contracts.Executor, dialect contracts.Dialect,
	metadata *table.Metadata[T],
) (*Repository[T], error) {
	if err := validateDependencies(executor, dialect, metadata); err != nil {
		return nil, err
	}
	return &Repository[T]{executor: executor, dialect: dialect, metadata: metadata}, nil
}

func validateDependencies[T contracts.TypedTable](
	executor contracts.Executor, dialect contracts.Dialect, metadata *table.Metadata[T],
) error {
	if err := validateRepositoryClient(executor, dialect); err != nil {
		return err
	}
	return validateRepositoryMetadata(metadata)
}

func validateRepositoryClient(executor contracts.Executor, dialect contracts.Dialect) error {
	if isNilPointer(executor) {
		return ErrNilExecutor
	}
	if isNilPointer(dialect) {
		return ErrNilDialect
	}
	return nil
}

func validateRepositoryMetadata[T contracts.TypedTable](metadata *table.Metadata[T]) error {
	if metadata == nil {
		return ErrNilMetadata
	}
	return nil
}

func isNilPointer(value any) bool {
	if value == nil {
		return true
	}
	ref := reflect.ValueOf(value)
	return ref.Kind() == reflect.Pointer && ref.IsNil()
}
