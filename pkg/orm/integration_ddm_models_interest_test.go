//go:build testcontainers

package orm_test

import (
	"testing"

	"github.com/nawaphonOHM/whatever/v3/pkg/orm"
	"github.com/stretchr/testify/require"
)

func newInterestMetadata(t *testing.T) *orm.Metadata[*Interest] {
	t.Helper()
	metadata, err := orm.NewTable(&Interest{}).
		PrimaryKey("Year", "Month", "Day", "CreatedTime").PrimaryKeyName("interest_pk").
		ColumnType("Value", "MONEY").ColumnType("CreatedTime", "TIME WITH TIME ZONE").
		NotNull("Year", "Month", "Value", "Interest", "CreatedTime", "Day", "Identity").
		Default("Identity", "uuidv4()").
		CheckConstraint("valid_date", "make_date(year, month, day) <= CURRENT_DATE").
		ConstraintComment("valid_date", "Checks every rows are valid date and not a future date").
		IndexWith("interest_identity_index", orm.IndexOptions{Method: "hash"}, "Identity").Build()
	require.NoError(t, err)
	return metadata
}

func newDDMModels(t *testing.T) ddmModels {
	return ddmModels{
		interestVersion: newInterestVersionMetadata(t),
		loan:            newLoanMetadata(t),
		interest:        newInterestMetadata(t),
	}
}
