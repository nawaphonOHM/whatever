//go:build testcontainers

// This is the text that must appear at the top of source files.

package orm_test

import (
	"context"
	"math"
	"testing"

	"github.com/nawaphonOHM/whatever/v3/pkg/orm"
	"github.com/stretchr/testify/require"
)

const (
	// interestValue is the value of the first active interest version.
	interestValue = 1.5
	// secondInterestValue tests uniqueness of the active flag.
	secondInterestValue = 2.0
	// negativeInterestValue tests the partial unique index on negative values.
	negativeInterestValue = -0.5
)

func TestDDMInterestVersionDefaultsAndPartialUniqueIndexes(t *testing.T) {
	ctx, client := startDDMIntegrationClient(t)
	repository := interestVersionRepository(t, client)
	record := insertInterestVersion(t, ctx, repository,
		&InterestVersion{Value: interestValue, IsUsed: true})
	assertInterestVersionDefaults(t, ctx, repository, record)
	assertInterestVersionUniqueFlags(t, ctx, repository)
	insertNegativeInterest(t, ctx, repository)
	require.NoError(t, repository.Insert(ctx, &InterestVersion{Value: interestValue, IsUsed: false}))
}

// insertInterestVersion inserts and returns an interest version.
func insertInterestVersion(t *testing.T, ctx context.Context,
	repository *orm.Repository[*InterestVersion], record *InterestVersion,
) *InterestVersion {

	t.Helper()
	require.NoError(t, repository.Insert(ctx, record))

	return record
}

// assertInterestVersionDefaults checks generated fields and persisted value.
func assertInterestVersionDefaults(t *testing.T, ctx context.Context,
	repository *orm.Repository[*InterestVersion], record *InterestVersion,
) {

	t.Helper()
	require.NotZero(t, record.Identity)
	require.NotZero(t, record.Version)
	require.False(t, record.CreatedDate.IsZero())

	found, err := repository.FindByKey(ctx, &InterestVersion{Identity: record.Identity})
	require.NoError(t, err)
	require.Equal(t, math.Float64bits(record.Value), math.Float64bits(found.Value))
}

// assertInterestVersionUniqueFlags checks that a second active version is rejected.
func assertInterestVersionUniqueFlags(t *testing.T, ctx context.Context, repo *orm.Repository[*InterestVersion]) {
	t.Helper()
	require.Error(t, repo.Insert(ctx, &InterestVersion{Value: secondInterestValue, IsUsed: true}))
}

// interestVersionRepository creates a repository for DDM interest versions.
func interestVersionRepository(t *testing.T, client *orm.Client) *orm.Repository[*InterestVersion] {
	t.Helper()

	repository, err := orm.NewRepository(client, newInterestVersionMetadata(t))
	require.NoError(t, err)

	return repository
}

// insertNegativeInterest checks that duplicate negative values are rejected.
func insertNegativeInterest(t *testing.T, ctx context.Context, repository *orm.Repository[*InterestVersion]) {
	t.Helper()

	record := &InterestVersion{Value: negativeInterestValue}
	require.NoError(t, repository.Insert(ctx, record))
	require.Error(t, repository.Insert(ctx, &InterestVersion{Value: negativeInterestValue}))
}
