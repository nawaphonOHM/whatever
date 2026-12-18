package ddl

import (
	"context"
	"errors"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/catalog"
)

type fakeInspector struct {
	tables map[string]*catalog.TableInfo
	err    error
	calls  []string
}

func (i *fakeInspector) InspectTable(ctx context.Context, name string) (*catalog.TableInfo, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	i.calls = append(i.calls, name)
	if i.err != nil {
		return nil, i.err
	}
	return i.tables[name], nil
}

func fakeInspectionError() error { return errors.New("inspection failed") }
