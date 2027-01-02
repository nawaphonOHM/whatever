package ddl

import (
	"context"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/catalog"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

type (
	// Manager applies a DDL mode to an ordered collection of table schemas.
	Manager struct {
		executor  contracts.Executor
		dialect   contracts.Dialect
		inspector catalog.Inspector
		tables    []contracts.TableSchema
		mode      managerMode
	}
)

// NewManager validates the inputs and initializes the components needed by the DDL mode.
func NewManager(source contracts.Provider, mode contracts.DDLMode, tables ...contracts.TableSchema) (*Manager, error) {
	parsedMode, err := validateManagerInputs(source, mode, tables)
	if err != nil {
		return nil, err
	}

	manager := &Manager{mode: managerModeFor(parsedMode), tables: append([]contracts.TableSchema(nil), tables...)}

	err = initializeProvider(manager, source)
	if err != nil {
		return nil, err
	}

	return manager, nil
}

// Apply executes the configured DDL mode and returns its cleanup session.
func (m *Manager) Apply(ctx context.Context) (*Session, error) {
	if m == nil {
		return nil, ErrNilProvider
	}

	return runManager(ctx, m)
}

// runManager invokes the configured mode handler and creates its cleanup session.
func runManager(ctx context.Context, manager *Manager) (*Session, error) {
	modeHandlers := map[managerMode]modeHandler{
		modeNone:       applyNone,
		modeValidate:   applyValidate,
		modeUpdate:     applyUpdate,
		modeCreate:     applyCreate,
		modeCreateDrop: applyCreate,
	}

	handler, ok := modeHandlers[manager.mode]
	if !ok {
		return nil, contracts.ErrInvalidDDLMode
	}

	err := handler(ctx, manager)
	if err != nil {
		return nil, err
	}

	return sessionForMode(ctx, manager), nil
}

// sessionForMode enables signal-triggered table cleanup only for create-drop mode.
func sessionForMode(ctx context.Context, manager *Manager) *Session {
	if manager.mode == modeCreateDrop {
		return newSignalSession(ctx, func(ctx context.Context) error {
			return dropTablesInTx(ctx, manager)
		}, nil, nil)
	}

	return newSession(nil)
}
