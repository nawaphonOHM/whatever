package table

import (
	"reflect"
	"testing"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
	"github.com/stretchr/testify/require"
)

type noTagRecord struct {
	Name string
	ID   int `db:"id"`
}

func (*noTagRecord) GetTableNameFor(reflect.Type) string { return "records" }

type valueRecord struct {
	ID int `db:"id"`
}

func (valueRecord) GetTableNameFor(reflect.Type) string { return "records" }

type emptyNameRecord struct {
	ID int `db:"id"`
}

func (*emptyNameRecord) GetTableNameFor(reflect.Type) string { return "" }

func TestBuildRejectsInvalidConfigurations(t *testing.T) {
	t.Run("missing primary key", func(t *testing.T) {
		_, err := NewBuilder(&validRecord{}).Build()
		require.ErrorIs(t, err, contracts.ErrNoPrimaryKey)
	})
	t.Run("missing db tag", func(t *testing.T) {
		_, err := NewBuilder(&noTagRecord{}).PrimaryKey(idField).Build()
		require.ErrorIs(t, err, contracts.ErrMissingDBTag)
	})
	t.Run("non pointer struct", func(t *testing.T) {
		_, err := NewBuilder(valueRecord{}).PrimaryKey(idField).Build()
		require.ErrorIs(t, err, contracts.ErrNotStructPointer)
	})
	t.Run("empty index", func(t *testing.T) {
		_, err := NewBuilder(&validRecord{}).PrimaryKey(idField).Index("", nameField).Build()
		require.ErrorIs(t, err, contracts.ErrEmptyIndex)
	})
	t.Run("index without fields", func(t *testing.T) {
		_, err := NewBuilder(&validRecord{}).PrimaryKey(idField).Index("ix_empty").Build()
		require.ErrorIs(t, err, contracts.ErrEmptyIndex)
	})
	t.Run("failing check", func(t *testing.T) {
		_, err := NewBuilder(&validRecord{}).PrimaryKey(idField).Check(func(...*reflect.StructField) bool {
			return false
		}).Build()
		require.ErrorIs(t, err, contracts.ErrCheckFailed)
	})
}

func TestBuildRejectsMissingTableName(t *testing.T) {
	_, err := NewBuilder(&emptyNameRecord{}).PrimaryKey(idField).Build()
	require.ErrorIs(t, err, contracts.ErrMissingTableName)
}
