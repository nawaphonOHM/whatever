// This is the text that must appear at the top of source files.

package ddl

import (
	"context"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/catalog"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

// applyUpdate attempts each table update in one transaction and logs transaction failures.
func applyUpdate(ctx context.Context, manager *Manager) error {
	err := manager.executor.InTx(ctx, func(txCtx context.Context) error {
		for _, table := range manager.tables {
			updateTable(txCtx, manager, table)
		}

		return nil
	})
	if err != nil {
		logUpdateTransactionFailure(ctx, err)
	}

	return nil
}

// updateTable inspects a table before attempting its schema updates.
func updateTable(ctx context.Context, manager *Manager, table contracts.TableSchema) {
	info, err := manager.inspector.InspectTable(ctx, table.QualifiedName())
	if err != nil {
		logInspectionFailure(ctx, table.TableName(), err)

		return
	}

	updateTableInfo(ctx, manager, table, info)
}

// updateTableInfo compares a table with its inspected state and applies its drifts.
func updateTableInfo(ctx context.Context, manager *Manager, table contracts.TableSchema, info *catalog.TableInfo) {
	drifts, err := diffTable(table, info, manager.dialect)
	if err != nil {
		logDiffFailure(ctx, table.TableName(), err)

		return
	}

	for index := range drifts {
		applyDrift(ctx, manager.executor, drifts[index])
	}
}

// applyDrift executes fixable drifts and logs those requiring manual intervention.
func applyDrift(ctx context.Context, executor contracts.Executor, item drift) {
	if !item.fixable {
		logDrift(ctx, item)

		return
	}

	applyStatement(ctx, executor, item, item.statement)
}
