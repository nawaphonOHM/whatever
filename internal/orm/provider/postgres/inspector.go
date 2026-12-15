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

func (i *schemaInspector) InspectTable(ctx context.Context, table string) (*catalog.TableInfo, error) {
	if i == nil || i.executor == nil {
		return nil, ErrNilClient
	}
	return inspectTableInfo(ctx, i.executor, table)
}

func inspectTableInfo(
	ctx context.Context, executor contracts.Executor, table string,
) (*catalog.TableInfo, error) {
	columns, err := inspectColumns(ctx, executor, table)
	if err != nil {
		return nil, err
	}
	if len(columns) == 0 {
		return nil, nil
	}
	return inspectTableIndexes(ctx, executor, table, columns)
}

func inspectTableIndexes(
	ctx context.Context, executor contracts.Executor, table string, columns []catalog.ColumnInfo,
) (*catalog.TableInfo, error) {
	primaryKey, err := inspectPrimaryKey(ctx, executor, table)
	if err != nil {
		return nil, fmt.Errorf("inspect primary key for %q: %w", table, err)
	}
	indexes, err := inspectIndexes(ctx, executor, table)
	if err != nil {
		return nil, fmt.Errorf("inspect indexes for %q: %w", table, err)
	}
	return &catalog.TableInfo{Name: table, Columns: columns, PrimaryKey: primaryKey, Indexes: indexes}, nil
}
