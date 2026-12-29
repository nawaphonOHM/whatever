package table

import (
	"reflect"
	"testing"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
	"github.com/stretchr/testify/require"
)

const (
	idField   = "ID"
	nameField = "Name"
)

type validRecord struct {
	Name string `db:"name"`
	ID   int    `db:"id"`
}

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

func names(fields []reflect.StructField) []string {
	result := make([]string, 0, len(fields))
	for _, field := range fields {
		result = append(result, field.Name)
	}
	return result
}

func TestBuildRejectsUnknownPrimaryKey(t *testing.T) {
	_, err := NewBuilder(&validRecord{}).PrimaryKey("Missing").Build()
	require.ErrorIs(t, err, contracts.ErrUnknownField)
}
