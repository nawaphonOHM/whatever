// This is the text that must appear at the top of source files.

package table

import (
	"testing"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
	"github.com/stretchr/testify/require"
)

const (
	// optionsNameField is the Go field used for column and index options.
	optionsNameField = "Name"
	// nameNotEmptySQL is a check and index predicate used by option tests.
	nameNotEmptySQL = "name <> ''"
)

func TestBuildRejectsInvalidCheckName(t *testing.T) {
	for _, name := range []string{"", `valid"; DROP TABLE options; --`} {
		t.Run(name, func(t *testing.T) {
			_, err := NewBuilder(&optionsRecord{Table: optionsTableName}).
				PrimaryKey(idField).CheckConstraint(name, nameNotEmptySQL).Build()
			require.ErrorIs(t, err, contracts.ErrInvalidConstraint)
		})
	}
}

func TestBuildRejectsUnknownConstraintComment(t *testing.T) {
	_, err := NewBuilder(&optionsRecord{Table: optionsTableName}).
		PrimaryKey(idField).ConstraintComment("missing", "comment").Build()
	require.ErrorIs(t, err, contracts.ErrUnknownConstraint)
}

func TestBuildRejectsUnknownColumnComment(t *testing.T) {
	_, err := NewBuilder(&optionsRecord{Table: optionsTableName}).
		PrimaryKey(idField).ColumnComment("Missing", "comment").Build()
	require.ErrorIs(t, err, contracts.ErrUnknownField)
}

func TestBuildRejectsInvalidIndexMethod(t *testing.T) {
	_, err := NewBuilder(&optionsRecord{Table: optionsTableName}).
		PrimaryKey(idField).IndexWith(
		"bad_method", contracts.IndexOptions{Method: "hash;DROP"}, optionsNameField,
	).Build()
	require.ErrorIs(t, err, contracts.ErrInvalidIndex)
}

func TestMetadataCopiesResolvedDDLSpecs(t *testing.T) {
	metadata := buildOptionsMetadata(t)
	require.Len(t, metadata.CheckConstraints(), 1)
	require.Len(t, metadata.IndexSpecs(), 1)
	require.Equal(t, "checked", metadata.CheckConstraints()[0].Comment)
	require.Equal(t, contracts.IndexOptions{Method: "hash", Where: nameNotEmptySQL, Unique: true},
		metadata.IndexSpecs()[0].Options)
	require.Empty(t, metadata.Indexes())
	require.Contains(t, metadata.UniqueKeys(), contracts.IndexName("ix_name"))
	require.Equal(t, "table", metadata.Comment())
	require.Equal(t, "column", metadata.ColumnSpec(0).Comment)
	assertMetadataSpecsCopied(t, metadata)
}

// buildOptionsMetadata constructs a table with check, index, and comment options.
func buildOptionsMetadata(t *testing.T) *Metadata[*optionsRecord] {
	t.Helper()

	metadata, err := NewBuilder(&optionsRecord{Table: optionsTableName}).
		PrimaryKey(idField).PrimaryKeyName("options_pk").
		CheckConstraint("positive_name", nameNotEmptySQL).ConstraintComment("positive_name", "checked").
		IndexWith("ix_name", contracts.IndexOptions{
			Unique: true, Method: "HASH", Where: nameNotEmptySQL,
		}, optionsNameField).Comment("table").ColumnComment(optionsNameField, "column").Build()
	require.NoError(t, err)

	return metadata
}

// assertMetadataSpecsCopied verifies that callers cannot mutate stored check and index specifications.
func assertMetadataSpecsCopied(t *testing.T, metadata *Metadata[*optionsRecord]) {
	t.Helper()

	checks := metadata.CheckConstraints()
	indexes := metadata.IndexSpecs()

	require.Len(t, checks, 1)
	require.Len(t, indexes, 1)
	require.Len(t, indexes[0].Fields, 1)

	checks[0].Comment = "changed"
	indexes[0].Fields[0].Name = "changed"

	require.Equal(t, "checked", metadata.CheckConstraints()[0].Comment)
	require.Equal(t, optionsNameField, metadata.IndexSpecs()[0].Fields[0].Name)
}
