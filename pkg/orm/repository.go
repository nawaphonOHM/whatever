package orm

import (
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/crud"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/table"
	batchconfig "github.com/nawaphonOHM/whatever/v3/internal/orm/batch/config"
)

func NewRepository[T contracts.TypedTable](
 client *Client, metadata *table.Metadata[T],
) (*Repository[T], error) {
	if client == nil {
		return nil, crud.ErrNilClient
	}
	configuration, err := batchconfig.LoadConfig()
	if err != nil {
		return nil, err
	}
	size, err := configuration.Bytes()
	if err != nil {
		return nil, err
	}
	return crud.NewRepositoryWithReadBatchSize(client.Executor(), client.Dialect(), metadata, size)
}

func NewRepositoryWithReadBatchSize[T contracts.TypedTable](
	client *Client, metadata *table.Metadata[T], size int64,
) (*Repository[T], error) {
	if client == nil {
		return nil, crud.ErrNilClient
	}
	return crud.NewRepositoryWithReadBatchSize(client.Executor(), client.Dialect(), metadata, size)
}
