//go:build testcontainers

// This is the text that must appear at the top of source files.

package orm_test

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/nawaphonOHM/whatever/v3/pkg/orm"
	"github.com/stretchr/testify/require"
)

const (
	// interestYear is the year in the sample composite key.
	interestYear = int32(2024)
	// interestMonth is the month in the sample composite key.
	interestMonth = int32(3)
	// interestDay is the day in the sample composite key.
	interestDay = int32(10)
	// interestTime is the time in the sample composite key.
	interestTime = "10:00:00+00"
	// interestRate is the sample interest rate.
	interestRate = 0.05
)

func TestDDMInterestReturnsUUIDAndFindsCompositeKey(t *testing.T) {
	ctx, client := startDDMIntegrationClient(t)
	repository := interestRepository(t, client)
	interest := sampleInterest()
	require.NoError(t, repository.Insert(ctx, interest))
	require.NotEqual(t, uuid.Nil, interest.Identity)

	found, err := repository.FindByKey(ctx, interestProbe())
	require.NoError(t, err)
	require.Equal(t, interest.Identity, found.Identity)
	require.Equal(t, "$1,000.00", found.Value)
	requireHashIndex(t, ctx, client)
}

// interestRepository creates a repository for DDM interest records.
func interestRepository(t *testing.T, client *orm.Client) *orm.Repository[*Interest] {
	t.Helper()

	repository, err := orm.NewRepository(client, newInterestMetadata(t))
	require.NoError(t, err)

	return repository
}

// sampleInterest returns a populated interest record for insertion.
func sampleInterest() *Interest {
	return &Interest{
		Year: interestYear, Month: interestMonth, Day: interestDay,
		Value: "1000", Interest: interestRate, CreatedTime: interestTime,
	}
}

// interestProbe returns the composite key of the sample interest record.
func interestProbe() *Interest {
	return &Interest{Year: interestYear, Month: interestMonth, Day: interestDay, CreatedTime: interestTime}
}

// requireHashIndex verifies the interest identity index uses the hash method.
func requireHashIndex(t *testing.T, ctx context.Context, client *orm.Client) {
	t.Helper()

	info, err := client.Inspector().InspectTable(ctx, orm.QualifiedName{Schema: "main", Table: "interest"})
	require.NoError(t, err)

	found := false
	for i := range info.Indexes {
		index := &info.Indexes[i]
		if index.Name == "interest_identity_index" {
			require.Equal(t, "hash", index.Method)

			found = true
		}
	}

	require.True(t, found)
}
