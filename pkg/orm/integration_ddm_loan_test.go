//go:build testcontainers

// This is the text that must appear at the top of source files.

package orm_test

import (
	"context"
	"testing"

	"github.com/nawaphonOHM/whatever/v3/pkg/orm"
	"github.com/stretchr/testify/require"
)

const (
	// loanYear is the year in the sample loan key.
	loanYear = int32(2024)
	// loanMonth is the month in the sample loan key.
	loanMonth = int32(3)
	// loanDay is the day in the sample loan key.
	loanDay = int32(10)
	// loanNumber distinguishes the sample loan on its date.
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

// loanRepository creates a repository for DDM loans.
func loanRepository(t *testing.T, client *orm.Client) *orm.Repository[*Loan] {
	t.Helper()

	repository, err := orm.NewRepository(client, newLoanMetadata(t))
	require.NoError(t, err)

	return repository
}

// assertLoanStored checks keyed and full reads of the inserted loan.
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

// loanProbe returns the composite key of the sample loan.
func loanProbe() *Loan {
	return &Loan{Year: loanYear, Month: loanMonth, Day: loanDay, Number: loanNumber}
}
