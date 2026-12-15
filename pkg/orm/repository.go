package orm

import (
	"github.com/nawaphonOHM/whatever/v3/internal/orm/batch/config"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/crud"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/table"
)

func NewRepository[T contracts.TypedTable](
	executor Executor, dialect Dialect, metadata *table.Metadata[T],
) (*Repository[T], error) {
	configuration, err := config.LoadConfig()
	if err != nil {
		return nil, err
	}
	size, err := configuration.Bytes()
	if err != nil {
		return nil, err
	}
	return crud.NewRepositoryWithReadBatchSize(executor, dialect, metadata, size)
}

func NewRepositoryWithReadBatchSize[T contracts.TypedTable](
	executor Executor, dialect Dialect, metadata *table.Metadata[T], size int64,
) (*Repository[T], error) {
	return crud.NewRepositoryWithReadBatchSize(executor, dialect, metadata, size)
}
