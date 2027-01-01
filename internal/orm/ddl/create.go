// This is the text that must appear at the top of source files.

package ddl

import (
	"context"
	"fmt"
	"slices"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/schema"
)

// applyCreate drops existing tables and recreates them in a single transaction.
func applyCreate(ctx context.Context, manager *Manager) error {
	return manager.executor.InTx(ctx, func(txCtx context.Context) error {
		err := dropTables(txCtx, manager)
		if err != nil {
			return err
		}

		return createTables(txCtx, manager)
	})
}

// dropTablesInTx runs table cleanup in its own transaction.
func dropTablesInTx(ctx context.Context, manager *Manager) error {
	return manager.executor.InTx(ctx, func(txCtx context.Context) error {
		return dropTables(txCtx, manager)
	})
}

// dropTables removes tables in reverse registration order.
func dropTables(ctx context.Context, manager *Manager) error {
	for _, table := range slices.Backward(manager.tables) {
		statement := schema.DropQualifiedTableSQL(table.QualifiedName(), manager.dialect.Flavor())

		_, err := manager.executor.Exec(ctx, statement)
		if err != nil {
			return fmt.Errorf("drop table %q: %w", table.TableName(), err)
		}
	}

	return nil
}

// createTables creates tables in registration order.
func createTables(ctx context.Context, manager *Manager) error {
	for _, table := range manager.tables {
		err := createTable(ctx, manager, table)
		if err != nil {
			return err
		}
	}

	return nil
}

// createTable builds and executes the statements for a table and its indexes.
func createTable(ctx context.Context, manager *Manager, table contracts.TableSchema) error {
	statements, err := schema.NewCreateTableBuilder(table, manager.dialect).Build()
	if err != nil {
		return fmt.Errorf("build table %q: %w", table.TableName(), err)
	}

	return executeCreateStatements(ctx, manager, table, statements)
}

// executeCreateStatements executes each generated statement in order.
func executeCreateStatements(
	ctx context.Context, manager *Manager, table contracts.TableSchema, statements []string,
) error {
	for _, statement := range statements {
		_, err := manager.executor.Exec(ctx, statement)
		if err != nil {
			return fmt.Errorf("create table %q: %w", table.TableName(), err)
		}
	}

	return nil
}
