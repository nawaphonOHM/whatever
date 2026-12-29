package postgres

import (
	"context"
	"fmt"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/catalog"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

const primaryKeyQuery = `
SELECT attribute.attname::text
FROM pg_index AS index_info
JOIN pg_class AS table_info ON table_info.oid = index_info.indrelid
JOIN pg_namespace AS table_schema ON table_schema.oid = table_info.relnamespace
JOIN LATERAL unnest(index_info.indkey) WITH ORDINALITY AS key(attnum, ordinal) ON true
JOIN pg_attribute AS attribute ON attribute.attrelid = table_info.oid AND attribute.attnum = key.attnum
WHERE table_schema.nspname = COALESCE(NULLIF($1, ''), current_schema())
  AND table_info.relname = $2 AND index_info.indisprimary
ORDER BY key.ordinal`

const indexesQuery = `
SELECT index_table.relname, index_info.indisunique,
       array_agg(COALESCE(attribute.attname::text, '<expression>') ORDER BY key.ordinal)::text[],
       access_method.amname, index_info.indpred IS NOT NULL
FROM pg_index AS index_info
JOIN pg_class AS table_info ON table_info.oid = index_info.indrelid
JOIN pg_namespace AS table_schema ON table_schema.oid = table_info.relnamespace
JOIN pg_class AS index_table ON index_table.oid = index_info.indexrelid
JOIN pg_am AS access_method ON access_method.oid = index_table.relam
JOIN LATERAL unnest(index_info.indkey) WITH ORDINALITY AS key(attnum, ordinal) ON true
LEFT JOIN pg_attribute AS attribute ON attribute.attrelid = table_info.oid AND attribute.attnum = key.attnum
WHERE table_schema.nspname = COALESCE(NULLIF($1, ''), current_schema())
  AND table_info.relname = $2 AND NOT index_info.indisprimary
GROUP BY index_table.relname, index_info.indisunique, access_method.amname, index_info.indpred IS NOT NULL
ORDER BY index_table.relname`

func inspectPrimaryKey(ctx context.Context, executor contracts.Executor,
	table contracts.QualifiedName,
) ([]string, error) {
	return inspectColumnNames(ctx, executor, primaryKeyQuery, table)
}

func inspectColumnNames(
	ctx context.Context, executor contracts.Executor, query string, table contracts.QualifiedName,
) ([]string, error) {
	var columns []string
	err := executor.Query(ctx, query, []any{table.Schema, table.Table}, func(row contracts.Row) error {
		var column string
		if err := row.Scan(&column); err != nil {
			return fmt.Errorf("scan key column for %q: %w", table.Table, err)
		}
		columns = append(columns, column)
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("query key columns for %q: %w", table.Table, err)
	}
	return columns, nil
}

func inspectIndexes(ctx context.Context, executor contracts.Executor,
	table contracts.QualifiedName,
) ([]catalog.IndexInfo, error) {
	var indexes []catalog.IndexInfo
	err := executor.Query(ctx, indexesQuery, []any{table.Schema, table.Table}, func(row contracts.Row) error {
		return appendIndexRow(&indexes, row)
	})
	if err != nil {
		return nil, fmt.Errorf("query indexes for %q: %w", table.Table, err)
	}
	return indexes, nil
}

func appendIndexRow(indexes *[]catalog.IndexInfo, row contracts.Row) error {
	var name string
	var unique bool
	var columns []string
	var method string
	var hasPredicate bool
	if err := row.Scan(&name, &unique, &columns, &method, &hasPredicate); err != nil {
		return fmt.Errorf("scan index row: %w", err)
	}
	*indexes = append(*indexes, catalog.IndexInfo{
		Name: name, Unique: unique, Columns: columns, Method: method, HasPredicate: hasPredicate,
	})
	return nil
}
