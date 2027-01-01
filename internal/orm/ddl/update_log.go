// This is the text that must appear at the top of source files.

package ddl

import (
	"context"
	"log/slog"

	"github.com/nawaphonOHM/whatever/v3/internal/logging/core"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

const (
	// tableAttribute identifies the affected table in update logs.
	tableAttribute = "table"
	// statementAttribute identifies the SQL statement in update logs.
	statementAttribute = "statement"
	// errorAttribute identifies a reported failure in update logs.
	errorAttribute = "error"
)

// logInspectionFailure records an unsuccessful table inspection during an update.
func logInspectionFailure(ctx context.Context, table string, err error) {
	core.WarnContext(ctx, "orm ddl update inspection failed", tableAttribute, table, errorAttribute, err)
}

// logDiffFailure records an unsuccessful schema comparison during an update.
func logDiffFailure(ctx context.Context, table string, err error) {
	core.WarnContext(ctx, "orm ddl update comparison failed", tableAttribute, table, errorAttribute, err)
}

// logDrift records a drift that cannot be applied automatically.
func logDrift(ctx context.Context, item drift) {
	core.WarnContext(ctx, "orm ddl update drift", tableAttribute, item.table, "drift", item.Error())
}

// applyStatement runs a drift statement in a transaction and logs its outcome.
func applyStatement(ctx context.Context, executor contracts.Executor, item drift, statement string) {
	err := executor.InTx(ctx, func(txCtx context.Context) error {
		_, err := executor.Exec(txCtx, statement)
		return err
	})
	if err != nil {
		core.WarnContext(ctx, "orm ddl update statement failed", tableAttribute, item.table,
			statementAttribute, statement, errorAttribute, err)

		return
	}

	core.WarnContext(ctx, "orm ddl update applied", slog.String(tableAttribute, item.table),
		slog.String(statementAttribute, statement))

	if item.notNull {
		core.WarnContext(ctx, "orm ddl update not-null constraint not applied",
			tableAttribute, item.table, "column", item.column)
	}
}

// logUpdateTransactionFailure records a failure of the enclosing update transaction.
func logUpdateTransactionFailure(ctx context.Context, err error) {
	core.WarnContext(ctx, "orm ddl update transaction failed", errorAttribute, err)
}
