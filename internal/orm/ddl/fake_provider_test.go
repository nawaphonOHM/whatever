package ddl

import (
	"context"
	"errors"
	"reflect"

	"github.com/huandu/go-sqlbuilder"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/catalog"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

type fakeProvider struct {
	executor          *fakeExecutor
	inspector         *fakeInspector
	dialect           fakeDialect
	executorRequests  int
	inspectorRequests int
	dialectRequests   int
}

func (p *fakeProvider) Executor() contracts.Executor {
	p.executorRequests++
	return p.executor
}

func (p *fakeProvider) Dialect() contracts.Dialect {
	p.dialectRequests++
	return p.dialect
}

func (p *fakeProvider) Inspector() catalog.Inspector {
	p.inspectorRequests++
	return p.inspector
}

type fakeExecutor struct {
	failErr    error
	statements []string
	arguments  [][]any
	failAt     int
}

func (e *fakeExecutor) Exec(ctx context.Context, statement string, args ...any) (int64, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	e.statements = append(e.statements, statement)
	e.arguments = append(e.arguments, args)
	if e.failAt == len(e.statements) {
		return 0, e.failErr
	}
	return 0, nil
}

func (*fakeExecutor) Query(context.Context, string, []any, func(contracts.Row) error) error {
	return nil
}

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

type fakeDialect struct{}

func (fakeDialect) Flavor() sqlbuilder.Flavor { return sqlbuilder.PostgreSQL }
func (fakeDialect) RegexOp(bool) string {
	return "~"
}

func (fakeDialect) ColumnType(fieldType reflect.Type, isPrimaryKey bool) (string, error) {
	_ = isPrimaryKey
	typeName := map[reflect.Kind]string{reflect.Int: "INTEGER", reflect.String: "TEXT"}[fieldType.Kind()]
	if typeName == "" {
		return "", contracts.ErrUnsupportedType
	}
	return typeName, nil
}

func fakeInspectionError() error { return errors.New("inspection failed") }
