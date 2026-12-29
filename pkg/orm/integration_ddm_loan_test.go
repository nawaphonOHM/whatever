//go:build testcontainers

package orm_test

import (
	"context"
	"testing"

	"github.com/nawaphonOHM/whatever/v3/pkg/orm"
	"github.com/stretchr/testify/require"
)

const (
	loanYear   = int32(2024)
	loanMonth  = int32(3)
	loanDay    = int32(10)
	loanNumber = int64(42)
)

func TestDDMLoanCompositeKeyCRUD(t *testing.T) {
	ctx, client := startDDMIntegrationClient(t)
	repository := loanRepository(t, client)
	loan := &Loan{Principal: "1000", Year: loanYear, Month: loanMonth, Day: loanDay, Number: loanNumber}
	require.NoError(t, repository.Insert(ctx, loan))
	assertLoanStored(t, ctx, repository)
	updateLoanPrincipal(t, ctx, repository)
	deleteLoan(t, ctx, repository)
}

func loanRepository(t *testing.T, client *orm.Client) *orm.Repository[*Loan] {
	t.Helper()
	repository, err := orm.NewRepository(client, newLoanMetadata(t))
	require.NoError(t, err)
	return repository
}

func assertLoanStored(t *testing.T, ctx context.Context, repository *orm.Repository[*Loan]) {
	t.Helper()
	probe := loanProbe()
	stored, err := repository.FindByKey(ctx, probe)
	require.NoError(t, err)
	require.Equal(t, "$1,000.00", stored.Principal)
	all, err := repository.FindAll(ctx)
	require.NoError(t, err)
	require.Len(t, all, 1)
}

func loanProbe() *Loan {
	return &Loan{Year: loanYear, Month: loanMonth, Day: loanDay, Number: loanNumber}
}
