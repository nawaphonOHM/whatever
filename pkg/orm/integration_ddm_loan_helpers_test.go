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
	// futureLoanYear makes the loan date invalid under the date check.
	futureLoanYear = int32(9999)
	// futureLoanNumber distinguishes the future-dated loan key.
	futureLoanNumber = int64(100)
)

func TestDDMLoanRejectsFutureDate(t *testing.T) {
	ctx, client := startDDMIntegrationClient(t)
	repository := loanRepository(t, client)
	loan := &Loan{Principal: "1", Year: futureLoanYear, Month: 1, Day: 1, Number: futureLoanNumber}
	require.Error(t, repository.Insert(ctx, loan))
}

// updateLoanPrincipal checks that an updated principal is persisted.
func updateLoanPrincipal(t *testing.T, ctx context.Context, repository *orm.Repository[*Loan]) {
	t.Helper()

	loan := loanProbe()

	loan.Principal = "2000"
	require.NoError(t, repository.Update(ctx, loan))

	updated, err := repository.FindByKey(ctx, loanProbe())
	require.NoError(t, err)
	require.Equal(t, "$2,000.00", updated.Principal)
}

// deleteLoan checks that deletion removes the sample loan.
func deleteLoan(t *testing.T, ctx context.Context, repository *orm.Repository[*Loan]) {
	t.Helper()

	count, err := repository.DeleteByKey(ctx, loanProbe())
	require.NoError(t, err)
	require.EqualValues(t, 1, count)

	_, err = repository.FindByKey(ctx, loanProbe())
	require.ErrorIs(t, err, orm.ErrNotFound)
}
