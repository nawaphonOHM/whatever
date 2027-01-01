// This is the text that must appear at the top of source files.

package ddl

import (
	"testing"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/catalog"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
	"github.com/stretchr/testify/require"
)

func TestDiffAcceptsMatchingFeatureCatalog(t *testing.T) {
	drifts, err := diffTable(buildFeatureDDLRecord(t), matchingFeatureInfo(), fakeDialect{})
	require.NoError(t, err)
	require.Empty(t, drifts)
}

func TestDiffReportsFeatureDrift(t *testing.T) {
	info := mismatchedFeatureInfo()
	drifts, err := diffTable(buildFeatureDDLRecord(t), info, fakeDialect{})
	require.NoError(t, err)

	kinds := driftKinds(drifts)
	require.Contains(t, kinds, driftIdentity)
	require.Contains(t, kinds, driftDefault)
	require.Contains(t, kinds, driftIndexMismatch)
	require.Contains(t, kinds, driftMissingCheck)
	require.Contains(t, kinds, driftComment)
	require.NotEmpty(t, validationDriftErrors(drifts))
}

// mismatchedFeatureInfo introduces identity, default, index, check, and comment drift.
func mismatchedFeatureInfo() *catalog.TableInfo {
	info := matchingFeatureInfo()

	info.Columns[0].Identity = contracts.IdentityByDefault
	info.Columns[1].HasDefault = false
	info.Columns[1].Comment = "outdated"
	info.Indexes[0].Method = "btree"
	info.Indexes[0].HasPredicate = false
	info.Checks = nil
	info.Comment = "outdated"
	info.PrimaryKeyComment = "outdated"

	return info
}

// newFeatureProvider supplies catalog metadata for the schema-qualified feature table.
func newFeatureProvider(info *catalog.TableInfo) *fakeProvider {
	return &fakeProvider{
		executor: &fakeExecutor{}, inspector: &fakeInspector{
			tables: map[string]*catalog.TableInfo{"main.feature_records": info},
		},
	}
}
