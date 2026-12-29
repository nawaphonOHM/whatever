package postgres

import (
	"context"
	"fmt"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/catalog"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

type schemaInspector struct {
	executor contracts.Executor
}

func newInspector(executor contracts.Executor) *schemaInspector {
	return &schemaInspector{executor: executor}
}

func (i *schemaInspector) InspectTable(ctx context.Context, table contracts.QualifiedName) (*catalog.TableInfo, error) {
	if i == nil || i.executor == nil {
		return nil, ErrNilClient
	}
	return inspectTableInfo(ctx, i.executor, table)
}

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

type inspectedIndexes struct {
	primaryKey []string
	indexes    []catalog.IndexInfo
}
