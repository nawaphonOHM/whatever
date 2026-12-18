package contracts

import "context"

type testTransactor interface {
	InTx(context.Context, func(context.Context) error) error
}

var _ testTransactor = Executor(nil)
