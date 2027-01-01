// This is the text that must appear at the top of source files.

package orm

import (
	batchconfig "github.com/nawaphonOHM/whatever/v3/internal/orm/batch/config"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/crud"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/table"
)

// NewRepository creates a repository using the environment's read batch size.
func NewRepository[T contracts.TypedTable](client *Client, metadata *table.Metadata[T]) (*Repository[T], error) {
	if client == nil {
		return nil, crud.ErrNilClient
	}

	size, err := environmentReadBatchSize()
	if err != nil {
		return nil, err
	}

	return crud.NewRepositoryWithReadBatchSize(client.Executor(), client.Dialect(), metadata, size)
}

// NewRepositoryWithReadBatchSize creates a repository with an explicit read batch size.
func NewRepositoryWithReadBatchSize[T contracts.TypedTable](
	client *Client, metadata *table.Metadata[T], size int64,
) (*Repository[T], error) {

	if client == nil {
		return nil, crud.ErrNilClient
	}

	return crud.NewRepositoryWithReadBatchSize(client.Executor(), client.Dialect(), metadata, size)
}

// environmentReadBatchSize loads and parses the configured read batch size.
func environmentReadBatchSize() (int64, error) {
	configuration, err := batchconfig.LoadConfig()
	if err != nil {
		return 0, err
	}

	return configuration.Bytes()
}
