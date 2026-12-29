//go:build testcontainers

package orm_test

import (
	"context"
	"testing"

	"github.com/nawaphonOHM/whatever/v3/pkg/orm"
	"github.com/stretchr/testify/require"
)

const (
	interestValue         = 1.5
	secondInterestValue   = 2.0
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

func insertInterestVersion(t *testing.T, ctx context.Context,
	repository *orm.Repository[*InterestVersion], record *InterestVersion,
) *InterestVersion {
	t.Helper()
	require.NoError(t, repository.Insert(ctx, record))
	return record
}

func assertInterestVersionDefaults(t *testing.T, ctx context.Context,
	repository *orm.Repository[*InterestVersion], record *InterestVersion,
) {
	t.Helper()
	require.NotZero(t, record.Identity)
	require.NotZero(t, record.Version)
	require.False(t, record.CreatedDate.IsZero())
	found, err := repository.FindByKey(ctx, &InterestVersion{Identity: record.Identity})
	require.NoError(t, err)
	require.Equal(t, record.Value, found.Value)
}

func assertInterestVersionUniqueFlags(t *testing.T, ctx context.Context,
	repository *orm.Repository[*InterestVersion],
) {
	t.Helper()
	require.Error(t, repository.Insert(ctx, &InterestVersion{Value: secondInterestValue, IsUsed: true}))
}

func interestVersionRepository(t *testing.T, client *orm.Client) *orm.Repository[*InterestVersion] {
	t.Helper()
	repository, err := orm.NewRepository(client, newInterestVersionMetadata(t))
	require.NoError(t, err)
	return repository
}

func insertNegativeInterest(t *testing.T, ctx context.Context,
	repository *orm.Repository[*InterestVersion],
) {
	t.Helper()
	record := &InterestVersion{Value: negativeInterestValue}
	require.NoError(t, repository.Insert(ctx, record))
	require.Error(t, repository.Insert(ctx, &InterestVersion{Value: negativeInterestValue}))
}
