// This is the text that must appear at the top of source files.

package ddl

import (
	"context"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/catalog"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

type (
	// fakeProvider exposes test components and counts requests for each one.
	fakeProvider struct {
		executor          *fakeExecutor
		inspector         *fakeInspector
		dialect           fakeDialect
		executorRequests  int
		inspectorRequests int
		dialectRequests   int
	}

	// fakeExecutor records statements and transaction depth and can fail a selected execution.
	fakeExecutor struct {
		failErr          error
		statements       []string
		arguments        [][]any
		transactionDepth []int
		executionDepth   []int
		failAt           int
	}

	// fakeTransactionDepthKey stores the fake transaction nesting depth in a context.
	fakeTransactionDepthKey struct{}
)

// Executor returns the fake executor and records the request.
func (p *fakeProvider) Executor() contracts.Executor {
	p.executorRequests++
	return p.executor
}

// Dialect returns the fake dialect and records the request.
func (p *fakeProvider) Dialect() contracts.Dialect {
	p.dialectRequests++
	return p.dialect
}

// Inspector returns the fake inspector and records the request.
func (p *fakeProvider) Inspector() catalog.Inspector {
	p.inspectorRequests++
	return p.inspector
}

// InTx records a nested transaction and invokes fn with the updated depth.
func (executor *fakeExecutor) InTx(ctx context.Context, fn func(context.Context) error) error {
	err := ctx.Err()
	if err != nil {
		return err
	}

	depth := transactionDepth(ctx) + 1

	executor.transactionDepth = append(executor.transactionDepth, depth)

	return fn(context.WithValue(ctx, fakeTransactionDepthKey{}, depth))
}

// Exec records a statement, its arguments and depth, then returns any configured failure.
func (executor *fakeExecutor) Exec(ctx context.Context, statement string, args ...any) (int64, error) {
	err := ctx.Err()
	if err != nil {
		return 0, err
	}

	executor.statements = append(executor.statements, statement)
	executor.arguments = append(executor.arguments, args)
	executor.executionDepth = append(executor.executionDepth, transactionDepth(ctx))

	if executor.failAt == len(executor.statements) {
		return 0, executor.failErr
	}

	return 0, nil
}

// Query satisfies the executor interface without returning rows.
func (*fakeExecutor) Query(context.Context, string, []any, func(contracts.Row) error) error {
	return nil
}

// transactionDepth reads the fake transaction depth, defaulting to zero.
func transactionDepth(ctx context.Context) int {
	depth, ok := ctx.Value(fakeTransactionDepthKey{}).(int)
	if !ok {
		return 0
	}

	return depth
}
