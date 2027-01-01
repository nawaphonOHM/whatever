// This is the text that must appear at the top of source files.

package ddl

import (
	"context"
	"errors"
	"fmt"

	"github.com/nawaphonOHM/whatever/v3/internal/logging/central"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

// applyValidate inspects all tables and reports any schema mismatches together.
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

// validateTable inspects one table and converts validation drifts into errors.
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

// validationDriftErrors retains only drifts that should fail validation.
func validationDriftErrors(drifts []drift) []error {
	var issues []error

	for index := range drifts {
		if drifts[index].validate {
			issues = append(issues, drifts[index])
		}
	}

	return issues
}
