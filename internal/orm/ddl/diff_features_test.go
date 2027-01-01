// This is the text that must appear at the top of source files.

package ddl

import (
	"reflect"
	"testing"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/catalog"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/table"
	"github.com/stretchr/testify/require"
)

type (
	// featureDDLRecord exercises column, index, constraint, and comment metadata.
	featureDDLRecord struct {
		ID    int `db:"id"`
		Value int `db:"value"`
	}
)

// GetTableNameFor supplies a schema-qualified table name for the feature fixture.
func (*featureDDLRecord) GetTableNameFor(reflect.Type) string { return "main.feature_records" }

// buildFeatureDDLRecord constructs a schema containing the supported DDL features.
func buildFeatureDDLRecord(tb testing.TB) *table.Metadata[*featureDDLRecord] {
	tb.Helper()

	metadata, err := table.NewBuilder(&featureDDLRecord{}).
		PrimaryKey("ID").PrimaryKeyName("feature_pk").Identity("ID", contracts.IdentityAlways).
		Default("Value", "0").CheckConstraint("valid_value", "value > 0").
		IndexWith("ix_value_hash", contracts.IndexOptions{
			Unique: true, Method: "hash", Where: "value > 0",
		}, "Value").
		Comment("feature table").ColumnComment("Value", "value column").
		ConstraintComment("valid_value", "valid values").ConstraintComment("feature_pk", "primary key").
		Build()
	require.NoError(tb, err)

	return metadata
}

// matchingFeatureInfo returns catalog metadata matching the feature fixture.
func matchingFeatureInfo() *catalog.TableInfo {
	return &catalog.TableInfo{
		Name: "feature_records", Schema: "main", Comment: "feature table", PrimaryKeyComment: "primary key",
		Columns: []catalog.ColumnInfo{
			{Name: "id", Type: "INTEGER", Identity: contracts.IdentityAlways},
			{Name: "value", Type: "INTEGER", Nullable: true, HasDefault: true, Comment: "value column"},
		},
		PrimaryKey: []string{"id"},
		Indexes: []catalog.IndexInfo{{
			Name: "ix_value_hash", Columns: []string{"value"}, Unique: true, Method: "hash", HasPredicate: true,
		}},
		Checks: []catalog.CheckInfo{{Name: "valid_value", Comment: "valid values"}},
	}
}
