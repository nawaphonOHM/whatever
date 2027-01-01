// This is the text that must appear at the top of source files.

package postgres

import (
	"context"
	"fmt"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/catalog"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

type (
	// schemaInspector reads PostgreSQL table metadata through an executor.
	schemaInspector struct {
		executor contracts.Executor
	}
	// inspectedIndexes holds a table's primary key and non-primary indexes.
	inspectedIndexes struct {
		primaryKey []string
		indexes    []catalog.IndexInfo
	}
)

// newInspector creates a schema inspector using the supplied executor.
func newInspector(executor contracts.Executor) *schemaInspector {
	return &schemaInspector{executor: executor}
}

// InspectTable returns the table metadata, or nil if the table does not exist.
func (i *schemaInspector) InspectTable(ctx context.Context, table contracts.QualifiedName) (*catalog.TableInfo, error) {
	if i == nil || i.executor == nil {
		return nil, ErrNilClient
	}

	return inspectTableInfo(ctx, i.executor, table)
}

// inspectTableInfo loads columns and returns nil when no columns are found.
func inspectTableInfo(
	ctx context.Context, executor contracts.Executor, name contracts.QualifiedName,
) (*catalog.TableInfo, error) {

	columns, err := inspectColumns(ctx, executor, name)
	if err != nil {
		return nil, err
	}

	if len(columns) == 0 {
		return nil, nil
	}

	return assembleInspectedTable(ctx, executor, name, columns)
}

// assembleInspectedTable combines columns with the table's indexes and comments.
func assembleInspectedTable(
	ctx context.Context, executor contracts.Executor, name contracts.QualifiedName, columns []catalog.ColumnInfo,
) (*catalog.TableInfo, error) {

	indexes, err := inspectTableIndexes(ctx, executor, name)
	if err != nil {
		return nil, err
	}

	comments, err := inspectTableComments(ctx, executor, name)
	if err != nil {
		return nil, err
	}

	return &catalog.TableInfo{
		Name: name.Table, Schema: name.Schema, Columns: columns,
		PrimaryKey: indexes.primaryKey, Indexes: indexes.indexes,
		Comment: comments.table, PrimaryKeyComment: comments.primaryKey, Checks: comments.checks,
	}, nil
}

// inspectTableIndexes loads the primary-key columns and non-primary indexes.
func inspectTableIndexes(ctx context.Context, executor contracts.Executor,
	name contracts.QualifiedName,
) (inspectedIndexes, error) {

	primaryKey, err := inspectPrimaryKey(ctx, executor, name)
	if err != nil {
		return inspectedIndexes{}, fmt.Errorf("inspect primary key for %q: %w", name.Table, err)
	}

	indexes, err := inspectIndexes(ctx, executor, name)
	if err != nil {
		return inspectedIndexes{}, fmt.Errorf("inspect indexes for %q: %w", name.Table, err)
	}

	return inspectedIndexes{primaryKey: primaryKey, indexes: indexes}, nil
}
