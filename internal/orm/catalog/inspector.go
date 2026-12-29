package catalog

import (
	"context"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts/qualname"
)

// Inspector reads the live schema for a named table.
type Inspector interface {
	// InspectTable returns (nil, nil) when the table does not exist.
	InspectTable(context.Context, qualname.Name) (*TableInfo, error)
}
