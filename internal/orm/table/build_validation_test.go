// This is the text that must appear at the top of source files.

package table

import (
	"reflect"
	"testing"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
	"github.com/stretchr/testify/require"
)

type (
	// noTagRecord has an exported field without a database tag.
	noTagRecord struct {
		Name string
		ID   int `db:"id"`
	}
	// valueRecord implements the table interface without requiring a pointer receiver.
	valueRecord struct {
		ID int `db:"id"`
	}
	// emptyNameRecord supplies an empty table name for validation tests.
	emptyNameRecord struct {
		ID int `db:"id"`
	}
)

// GetTableNameFor returns the fixture's table name.
func (*noTagRecord) GetTableNameFor(reflect.Type) string { return "records" }

// GetTableNameFor returns the fixture's table name using a value receiver.
func (valueRecord) GetTableNameFor(reflect.Type) string { return "records" }

// GetTableNameFor returns an invalid empty table name.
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
