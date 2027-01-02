package ddl

import (
	"context"
)

type (
	// modeHandler applies one DDL mode to a manager's table schemas.
	modeHandler func(context.Context, *Manager) error
)

// applyNone leaves the database unchanged for the disabled DDL mode.
func applyNone(context.Context, *Manager) error { return nil }
