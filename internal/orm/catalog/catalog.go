package catalog

// ColumnInfo describes one normalized database column.
type ColumnInfo struct {
	Name     string
	Type     string
	Nullable bool
}

// IndexInfo describes one non-primary-key database index.
type IndexInfo struct {
	Name    string
	Columns []string
	Unique  bool
}

// TableInfo describes a table as observed in the live database.
type TableInfo struct {
	Name       string
	Columns    []ColumnInfo
	PrimaryKey []string
	Indexes    []IndexInfo
}
