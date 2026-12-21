package ddl

import (
	"context"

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
	failErr          error
	statements       []string
	arguments        [][]any
	transactionDepth []int
	executionDepth   []int
	failAt           int
}

type fakeTransactionDepthKey struct{}

func (e *fakeExecutor) InTx(ctx context.Context, fn func(context.Context) error) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	depth := transactionDepth(ctx) + 1
	e.transactionDepth = append(e.transactionDepth, depth)
	return fn(context.WithValue(ctx, fakeTransactionDepthKey{}, depth))
}

func (e *fakeExecutor) Exec(ctx context.Context, statement string, args ...any) (int64, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	e.statements = append(e.statements, statement)
	e.arguments = append(e.arguments, args)
	e.executionDepth = append(e.executionDepth, transactionDepth(ctx))
	if e.failAt == len(e.statements) {
		return 0, e.failErr
	}
	return 0, nil
}

func (*fakeExecutor) Query(context.Context, string, []any, func(contracts.Row) error) error {
	return nil
}

func transactionDepth(ctx context.Context) int {
	depth, ok := ctx.Value(fakeTransactionDepthKey{}).(int)
	if !ok {
		return 0
	}
	return depth
}
