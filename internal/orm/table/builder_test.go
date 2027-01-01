// This is the text that must appear at the top of source files.

package table

import (
	"reflect"
	"testing"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
	"github.com/stretchr/testify/require"
)

type (
	// validRecord is a mapped table fixture with a name and integer key.
	validRecord struct {
		Name string `db:"name"`
		ID   int    `db:"id"`
	}
)

const (
	// idField identifies the fixture's key field by its Go name.
	idField = "ID"
	// nameField identifies the fixture's name field by its Go name.
	nameField = "Name"
)

// GetTableNameFor returns the fixture's table name.
func (*validRecord) GetTableNameFor(reflect.Type) string { return "records" }

func TestBuildCreatesValidatedMetadata(t *testing.T) {
	builder := NewBuilder(&validRecord{}).
		PrimaryKey(idField).NotNull(nameField).Unique("uq_name", nameField).Index("ix_name", nameField)
	metadata, err := builder.Build()
	require.NoError(t, err)
	require.Equal(t, "records", metadata.TableName())
	require.Equal(t, idField, metadata.PrimaryKey().Name)
	require.Equal(t, []string{nameField}, names(metadata.NotNullFields()))
	require.Equal(t, []string{nameField}, names(metadata.Indexes()["ix_name"]))
	require.Equal(t, []string{nameField}, names(metadata.UniqueKeys()["uq_name"]))
}

func TestBuildReusesMappingForSameType(t *testing.T) {
	first, err := NewBuilder(&validRecord{}).PrimaryKey(idField).Identity(idField, contracts.IdentityByDefault).Build()
	require.NoError(t, err)

	second, err := NewBuilder(&validRecord{}).PrimaryKey(idField).Identity(idField, contracts.IdentityByDefault).Build()
	require.NoError(t, err)
	require.Same(t, first.Mapping(), second.Mapping())
	require.Equal(t, "id", first.PrimaryKeyColumn())
	require.True(t, first.IdentityPrimaryKey())
}

func TestBuildRunsChecksWithMappedFields(t *testing.T) {
	called := false
	metadata, err := NewBuilder(&validRecord{}).PrimaryKey(idField).Check(func(fields ...*reflect.StructField) bool {
		called = len(fields) == 2 && fields[0].Name == nameField && fields[1].Name == idField
		fields[0].Name = "Changed"

		return called
	}).Build()
	require.NoError(t, err)
	require.NotNil(t, metadata)
	require.True(t, called)
	require.Equal(t, nameField, metadata.Fields()[0].Name)
}

func TestBuildRejectsUnknownPrimaryKey(t *testing.T) {
	_, err := NewBuilder(&validRecord{}).PrimaryKey("Missing").Build()
	require.ErrorIs(t, err, contracts.ErrUnknownField)
}

// names collects Go field names in their original order.
func names(fields []reflect.StructField) []string {
	result := make([]string, 0, len(fields))
	for index := range fields {
		result = append(result, fields[index].Name)
	}

	return result
}
