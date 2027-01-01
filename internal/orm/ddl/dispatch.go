// This is the text that must appear at the top of source files.

package ddl

import (
	"context"
)

type (
	// modeHandler applies one DDL mode to a manager's table schemas.
	modeHandler func(context.Context, *Manager) error
)

var (
	// modeHandlers associates each internal mode with its DDL operation.
	modeHandlers = map[managerMode]modeHandler{
		modeNone:       applyNone,
		modeValidate:   applyValidate,
		modeUpdate:     applyUpdate,
		modeCreate:     applyCreate,
		modeCreateDrop: applyCreate,
	}
)

// applyNone leaves the database unchanged for the disabled DDL mode.
func applyNone(context.Context, *Manager) error { return nil }
