package catalog

import "context"

// Inspector reads the live schema for a named table.
type Inspector interface {
	// InspectTable returns (nil, nil) when the table does not exist.
	InspectTable(context.Context, string) (*TableInfo, error)
}
