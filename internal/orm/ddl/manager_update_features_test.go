// This is the text that must appear at the top of source files.

package ddl

import (
	"strings"
	"testing"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/catalog"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
	"github.com/stretchr/testify/require"
)

const (
	// expectedFeatureUpdateStatements counts repairs for the missing feature objects.
	expectedFeatureUpdateStatements = 6
)

func TestUpdateAddsMissingChecksIndexesAndComments(t *testing.T) {
	provider := newFeatureProvider(matchingFeatureInfo())
	removeFeatureDDLObjects(provider.inspector.tables["main.feature_records"])

	output := runFeatureUpdate(t, provider)
	require.Len(t, provider.executor.statements, expectedFeatureUpdateStatements)
	require.Contains(t, provider.executor.statements[0], `USING hash ("value") WHERE value > 0`)
	require.Contains(t, provider.executor.statements[1], `ADD CONSTRAINT "valid_value" CHECK (value > 0)`)
	require.Contains(t, strings.Join(provider.executor.statements, "\n"), `COMMENT ON TABLE "main"."feature_records"`)
	require.Contains(t, output, "orm ddl update applied")
}

// removeFeatureDDLObjects clears the checks, indexes, and comments repaired by the test.
func removeFeatureDDLObjects(info *catalog.TableInfo) {
	info.Checks = nil
	info.Indexes = nil
	info.Comment = ""
	info.PrimaryKeyComment = ""
	info.Columns[1].Comment = ""
}

// runFeatureUpdate applies the feature schema and returns captured warning logs.
func runFeatureUpdate(t *testing.T, provider *fakeProvider) string {
	t.Helper()

	output, cleanup := captureWarningLogs()
	t.Cleanup(cleanup)

	manager, err := NewManager(provider, contracts.DDLUpdate, buildFeatureDDLRecord(t))
	require.NoError(t, err)

	_, err = manager.Apply(t.Context())
	require.NoError(t, err)

	return output()
}
