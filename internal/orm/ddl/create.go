package ddl

import (
	"context"
	"fmt"
	"slices"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/schema"
)

func applyCreate(ctx context.Context, manager *Manager) error {
	return manager.executor.InTx(ctx, func(txCtx context.Context) error {
		if err := dropTables(txCtx, manager); err != nil {
			return err
		}
		return createTables(txCtx, manager)
	})
}

func dropTablesInTx(ctx context.Context, manager *Manager) error {
	return manager.executor.InTx(ctx, func(txCtx context.Context) error {
		return dropTables(txCtx, manager)
	})
}

func dropTables(ctx context.Context, manager *Manager) error {
	for _, table := range slices.Backward(manager.tables) {
		statement := schema.DropQualifiedTableSQL(table.QualifiedName(), manager.dialect.Flavor())
		if _, err := manager.executor.Exec(ctx, statement); err != nil {
			return fmt.Errorf("drop table %q: %w", table.TableName(), err)
		}
	}
	return nil
}

func createTables(ctx context.Context, manager *Manager) error {
	for _, table := range manager.tables {
		if err := createTable(ctx, manager, table); err != nil {
			return err
		}
	}
	return nil
}

func createTable(ctx context.Context, manager *Manager, table contracts.TableSchema) error {
	statements, err := schema.NewCreateTableBuilder(table, manager.dialect).Build()
	if err != nil {
		return fmt.Errorf("build table %q: %w", table.TableName(), err)
	}
	return executeCreateStatements(ctx, manager, table, statements)
}

func executeCreateStatements(
	ctx context.Context, manager *Manager, table contracts.TableSchema, statements []string,
) error {
	for _, statement := range statements {
		if _, err := manager.executor.Exec(ctx, statement); err != nil {
			return fmt.Errorf("create table %q: %w", table.TableName(), err)
		}
	}
	return nil
}
