package ddl

import (
	"context"
	"errors"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/catalog"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

type (
	// fakeInspector returns configured table metadata and records inspected names.
	fakeInspector struct {
		tables map[string]*catalog.TableInfo
		err    error
		calls  []string
	}
)

var (
	// ErrDDLInspectionFailed simulates an inspector failure.
	ErrDDLInspectionFailed = errors.New("inspection failed")
	// ErrDDLStatementFailed simulates a DDL statement execution failure.
	ErrDDLStatementFailed = errors.New("statement failed")
)

// InspectTable checks the context before looking up a qualified table name.
func (inspector *fakeInspector) InspectTable(ctx context.Context,
	name contracts.QualifiedName,
) (*catalog.TableInfo, error) {
	err := ctx.Err()
	if err != nil {
		return nil, err
	}

	return inspector.inspectNamedTable(name)
}

// inspectNamedTable returns the configured error or records and looks up the name.
func (inspector *fakeInspector) inspectNamedTable(name contracts.QualifiedName) (*catalog.TableInfo, error) {
	if inspector.err != nil {
		return nil, inspector.err
	}

	key := name.Table
	if name.Schema != "" {
		key = name.Schema + "." + name.Table
	}

	inspector.calls = append(inspector.calls, key)

	return inspector.tables[key], nil
}
