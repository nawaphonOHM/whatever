// This is the text that must appear at the top of source files.

package catalog

import (
	"context"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts/qualname"
)

type (
	// Inspector reads the live schema for a named table.
	Inspector interface {
		// InspectTable returns (nil, nil) when the table does not exist.
		InspectTable(ctx context.Context, name qualname.Name) (*TableInfo, error)
	}
)
