package contracts_test

import (
	"context"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

type (
	// testTransactor verifies the executor exposes transaction execution.
	testTransactor interface {
		InTx(_ context.Context, _ func(context.Context) error) error
	}
)

var (
	_ testTransactor = contracts.Executor(nil)
)
