package ddl

import (
	"context"
	"errors"
	"fmt"

	"github.com/nawaphonOHM/whatever/v3/internal/logging/central"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

func applyValidate(ctx context.Context, manager *Manager) error {
	var issues []error
	for _, table := range manager.tables {
		issues = append(issues, validateTable(ctx, manager, table)...)
	}
	if len(issues) == 0 {
		return nil
	}
	issues = append([]error{ErrSchemaMismatch}, issues...)
	err := errors.Join(issues...)
	central.ExitWithAbnormal(ctx, "orm ddl validate failed", err, nil)
	return err
}

func validateTable(ctx context.Context, manager *Manager, table contracts.TableSchema) []error {
	info, err := manager.inspector.InspectTable(ctx, table.QualifiedName())
	if err != nil {
		return []error{fmt.Errorf("inspect table %q: %w", table.TableName(), err)}
	}
	drifts, err := diffTable(table, info, manager.dialect)
	if err != nil {
		return []error{fmt.Errorf("compare table %q: %w", table.TableName(), err)}
	}
	return validationDriftErrors(drifts)
}

func validationDriftErrors(drifts []drift) []error {
	var issues []error
	for _, item := range drifts {
		if item.validate {
			issues = append(issues, item)
		}
	}
	return issues
}
