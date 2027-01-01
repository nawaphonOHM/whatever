//go:build testcontainers

// This is the text that must appear at the top of source files.

package orm_test

import (
	"testing"

	"github.com/nawaphonOHM/whatever/v3/pkg/orm"
	"github.com/stretchr/testify/require"
)

// newLoanMetadata describes the DDM loan table and its date constraint.
func newLoanMetadata(t *testing.T) *orm.Metadata[*Loan] {
	t.Helper()

	metadata, err := orm.NewTable(&Loan{}).
		PrimaryKey("Year", "Month", "Day", "Number").PrimaryKeyName("loan_pk").
		ColumnType("Principal", "MONEY").NotNull("Principal", "Year", "Month", "Day", "Number").
		CheckConstraint("valid_date", "make_date(year, month, day) <= CURRENT_DATE").
		Comment("loan record").
		ConstraintComment("valid_date", "Checks every rows are valid date and not a future date").Build()
	require.NoError(t, err)

	return metadata
}
