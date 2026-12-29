package crud

import (
	"context"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/schema"
)

func (r *Repository[T]) CreateSchema(ctx context.Context) error {
	statements, err := schema.NewCreateTableBuilder(r.metadata, r.dialect).Build()
	if err != nil {
		return err
	}
	return r.write(ctx, func(txCtx context.Context) error {
		return executeSchemaStatements(txCtx, r.executor, statements)
	})
}

func executeSchemaStatements(ctx context.Context, executor contracts.Executor, statements []string) error {
	for _, statement := range statements {
		if _, err := executor.Exec(ctx, statement); err != nil {
			return err
		}
	}
	return nil
}
