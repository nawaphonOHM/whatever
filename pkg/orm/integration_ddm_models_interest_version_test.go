//go:build testcontainers

// This is the text that must appear at the top of source files.

package orm_test

import (
	"testing"

	"github.com/nawaphonOHM/whatever/v3/pkg/orm"
	"github.com/stretchr/testify/require"
)

// newInterestVersionMetadata describes the DDM interest version table and indexes.
func newInterestVersionMetadata(t *testing.T) *orm.Metadata[*InterestVersion] {
	t.Helper()

	metadata, err := orm.NewTable(&InterestVersion{}).
		PrimaryKey("Identity").Identity("Identity", orm.IdentityAlways).
		Identity("Version", orm.IdentityByDefault).Unique("interest_version_pk_2", "Version").
		ColumnType("CreatedDate", "DATE").Default("CreatedDate", "date((now() AT TIME ZONE 'UTC'::text))").
		NotNull("CreatedDate", "IsUsed").Comment("stores all possible interest").
		ColumnComment("Version", "log the row version").ColumnComment("Value", "interest value").
		IndexWith("interest_version_is_used_uindex", orm.IndexOptions{
			Unique: true, Where: "is_used = true",
		}, "IsUsed").
		IndexWith("interest_version_value_uindex", orm.IndexOptions{
			Unique: true, Where: "value < (0)::double precision",
		}, "Value").Build()
	require.NoError(t, err)

	return metadata
}
