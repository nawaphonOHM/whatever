// This is the text that must appear at the top of source files.

package crud

import (
	"context"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/schema"
)

// CreateSchema executes the table and index creation statements in a transaction.
func (repo *Repository[T]) CreateSchema(ctx context.Context) error {
	statements, err := schema.NewCreateTableBuilder(repo.metadata, repo.dialect).Build()
	if err != nil {
		return err
	}

	return repo.write(ctx, func(txCtx context.Context) error {
		return executeSchemaStatements(txCtx, repo.executor, statements)
	})
}

// executeSchemaStatements executes each schema statement in order, stopping on error.
func executeSchemaStatements(ctx context.Context, executor contracts.Executor, statements []string) error {
	for _, statement := range statements {
		_, err := executor.Exec(ctx, statement)
		if err != nil {
			return err
		}
	}

	return nil
}
