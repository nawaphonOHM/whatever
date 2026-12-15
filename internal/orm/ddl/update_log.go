package ddl

import (
	"context"
	"log/slog"

	"github.com/nawaphonOHM/whatever/v3/internal/logging/core"
)

const (
	tableAttribute     = "table"
	statementAttribute = "statement"
)

func logInspectionFailure(ctx context.Context, table string, err error) {
	core.WarnContext(ctx, "orm ddl update inspection failed", tableAttribute, table, "error", err)
}

func logDiffFailure(ctx context.Context, table string, err error) {
	core.WarnContext(ctx, "orm ddl update comparison failed", tableAttribute, table, "error", err)
}

func logDrift(ctx context.Context, item drift) {
	core.WarnContext(ctx, "orm ddl update drift", tableAttribute, item.table, "drift", item.Error())
}

func applyStatement(ctx context.Context, executor interface {
	Exec(context.Context, string, ...any) (int64, error)
}, item drift, statement string) {
	if _, err := executor.Exec(ctx, statement); err != nil {
		core.WarnContext(ctx, "orm ddl update statement failed", tableAttribute, item.table,
			statementAttribute, statement, "error", err)
		return
	}
	core.WarnContext(ctx, "orm ddl update applied", slog.String(tableAttribute, item.table),
		slog.String(statementAttribute, statement))
	if item.notNull {
		core.WarnContext(ctx, "orm ddl update not-null constraint not applied",
			tableAttribute, item.table, "column", item.column)
	}
}
