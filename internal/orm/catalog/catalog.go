package catalog

import (
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts/check"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts/identitykind"
)

// ColumnInfo describes one normalized database column.
type ColumnInfo struct {
	Name       string
	Type       string
	Comment    string
	Nullable   bool
	HasDefault bool
	Identity   identitykind.Kind
}

// IndexInfo describes one non-primary-key database index.
type IndexInfo struct {
	Name         string
	Method       string
	Columns      []string
	Unique       bool
	HasPredicate bool
}

type CheckInfo = check.Spec

// TableInfo describes a table as observed in the live database.
type TableInfo struct {
	Name              string
	Schema            string
	Comment           string
	PrimaryKeyComment string
	Columns           []ColumnInfo
	PrimaryKey        []string
	Indexes           []IndexInfo
	Checks            []CheckInfo
}
