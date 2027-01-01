// This is the text that must appear at the top of source files.

package postgres

import (
	"context"
	"fmt"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/catalog"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

type (
	// inspectionComments collects table, primary-key, and check-constraint comments.
	inspectionComments struct {
		table      string
		primaryKey string
		checks     []catalog.CheckInfo
	}
)

const (
	// tableCommentQuery reads the selected table's comment.
	tableCommentQuery = `
SELECT COALESCE(obj_description(table_info.oid, 'pg_class'), '')
FROM pg_class AS table_info
JOIN pg_namespace AS table_schema ON table_schema.oid = table_info.relnamespace
WHERE table_schema.nspname = COALESCE(NULLIF($1, ''), current_schema()) AND table_info.relname = $2`

	// primaryKeyCommentQuery reads the selected table's primary-key constraint comment.
	primaryKeyCommentQuery = `
SELECT COALESCE(obj_description(constraint_info.oid, 'pg_constraint'), '')
FROM pg_constraint AS constraint_info
JOIN pg_class AS table_info ON table_info.oid = constraint_info.conrelid
JOIN pg_namespace AS table_schema ON table_schema.oid = table_info.relnamespace
WHERE table_schema.nspname = COALESCE(NULLIF($1, ''), current_schema())
  AND table_info.relname = $2 AND constraint_info.contype = 'p'`

	// checkCommentsQuery reads check-constraint names and comments for the selected table.
	checkCommentsQuery = `
SELECT constraint_info.conname, COALESCE(obj_description(constraint_info.oid, 'pg_constraint'), '')
FROM pg_constraint AS constraint_info
JOIN pg_class AS table_info ON table_info.oid = constraint_info.conrelid
JOIN pg_namespace AS table_schema ON table_schema.oid = table_info.relnamespace
WHERE table_schema.nspname = COALESCE(NULLIF($1, ''), current_schema())
  AND table_info.relname = $2 AND constraint_info.contype = 'c'
ORDER BY constraint_info.conname`
)

// inspectTableComments loads table, primary-key, and check-constraint comments.
func inspectTableComments(ctx context.Context, executor contracts.Executor,
	table contracts.QualifiedName,
) (inspectionComments, error) {

	comments, err := inspectObjectComments(ctx, executor, table)
	if err != nil {
		return inspectionComments{}, err
	}

	comments.checks, err = inspectCheckComments(ctx, executor, table)

	return comments, err
}

// inspectObjectComments loads the table and primary-key comments.
func inspectObjectComments(ctx context.Context, executor contracts.Executor,
	table contracts.QualifiedName,
) (inspectionComments, error) {

	comment, err := inspectSingleComment(ctx, executor, tableCommentQuery, table)
	if err != nil {
		return inspectionComments{}, err
	}

	primaryKey, err := inspectSingleComment(ctx, executor, primaryKeyCommentQuery, table)

	return inspectionComments{table: comment, primaryKey: primaryKey}, err
}

// inspectSingleComment runs a comment query and returns an empty string when it finds no rows.
func inspectSingleComment(ctx context.Context, executor contracts.Executor, query string,
	table contracts.QualifiedName,
) (string, error) {

	var comment string

	err := executor.Query(ctx, query, []any{table.Schema, table.Table}, func(row contracts.Row) error {
		return row.Scan(&comment)
	})
	if err != nil {
		return "", fmt.Errorf("inspect comment for %q: %w", table.Table, err)
	}

	return comment, nil
}

// inspectCheckComments loads check-constraint names and their comments.
func inspectCheckComments(ctx context.Context, executor contracts.Executor,
	table contracts.QualifiedName,
) ([]catalog.CheckInfo, error) {

	var checks []catalog.CheckInfo

	err := executor.Query(ctx, checkCommentsQuery, []any{table.Schema, table.Table}, func(row contracts.Row) error {
		var check catalog.CheckInfo

		err := row.Scan(&check.Name, &check.Comment)
		if err != nil {
			return fmt.Errorf("scan check comment for %q: %w", table.Table, err)
		}

		checks = append(checks, check)

		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("inspect check comments for %q: %w", table.Table, err)
	}

	return checks, nil
}
