// This is the text that must appear at the top of source files.

package catalog

import (
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts/check"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts/identitykind"
)

type (
	// ColumnInfo describes one normalized database column.
	ColumnInfo struct {
		Name       string
		Type       string
		Comment    string
		Nullable   bool
		HasDefault bool
		Identity   identitykind.Kind
	}

	// IndexInfo describes one non-primary-key database index.
	IndexInfo struct {
		Name         string
		Method       string
		Columns      []string
		Unique       bool
		HasPredicate bool
	}

	// CheckInfo describes a database check constraint.
	CheckInfo = check.Spec

	// TableInfo describes a table as observed in the live database.
	TableInfo struct {
		Name              string
		Schema            string
		Comment           string
		PrimaryKeyComment string
		Columns           []ColumnInfo
		PrimaryKey        []string
		Indexes           []IndexInfo
		Checks            []CheckInfo
	}
)
