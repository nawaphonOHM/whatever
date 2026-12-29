package ddl

import (
	"context"
	"errors"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/catalog"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

type fakeInspector struct {
	tables map[string]*catalog.TableInfo
	err    error
	calls  []string
}

func (i *fakeInspector) InspectTable(ctx context.Context, name contracts.QualifiedName) (*catalog.TableInfo, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return i.inspectNamedTable(name)
}

func (i *fakeInspector) inspectNamedTable(name contracts.QualifiedName) (*catalog.TableInfo, error) {
	if i.err != nil {
		return nil, i.err
	}
	key := name.Table
	if name.Schema != "" {
		key = name.Schema + "." + name.Table
	}
	i.calls = append(i.calls, key)
	return i.tables[key], nil
}

func fakeInspectionError() error { return errors.New("inspection failed") }
