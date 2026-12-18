package postgres

import (
	"context"
	"fmt"
	"strings"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/catalog"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

const columnsQuery = `
SELECT column_name, udt_name, is_nullable
FROM information_schema.columns
WHERE table_schema = current_schema() AND table_name = $1
ORDER BY ordinal_position`

func inspectColumns(ctx context.Context, executor contracts.Executor, table string) ([]catalog.ColumnInfo, error) {
	var columns []catalog.ColumnInfo
	err := executor.Query(ctx, columnsQuery, []any{table}, func(row contracts.Row) error {
		var name, databaseType, nullable string
		if err := row.Scan(&name, &databaseType, &nullable); err != nil {
			return fmt.Errorf("scan column for %q: %w", table, err)
		}
		columns = append(columns, catalog.ColumnInfo{
			Name: name, Type: normalizePostgresType(databaseType), Nullable: strings.EqualFold(nullable, "YES"),
		})
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("query columns for %q: %w", table, err)
	}
	return columns, nil
}
