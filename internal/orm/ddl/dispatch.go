package ddl

import (
	"context"
)

type modeHandler func(context.Context, *Manager) error

var modeHandlers = map[managerMode]modeHandler{
	modeNone:       applyNone,
	modeValidate:   applyValidate,
	modeUpdate:     applyUpdate,
	modeCreate:     applyCreate,
	modeCreateDrop: applyCreate,
}

func applyNone(context.Context, *Manager) error { return nil }
