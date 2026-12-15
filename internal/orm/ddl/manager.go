package ddl

import (
	"context"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/catalog"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

type Manager struct {
	executor  contracts.Executor
	dialect   contracts.Dialect
	inspector catalog.Inspector
	tables    []contracts.TableSchema
	mode      managerMode
}

func NewManager(
	provider contracts.Provider, mode contracts.DDLMode, tables ...contracts.TableSchema,
) (*Manager, error) {
	parsedMode, err := validateManagerInputs(provider, mode, tables)
	if err != nil {
		return nil, err
	}
	manager := &Manager{mode: managerModeFor(parsedMode), tables: append([]contracts.TableSchema(nil), tables...)}
	if err := initializeProvider(manager, provider); err != nil {
		return nil, err
	}
	return manager, nil
}

func (m *Manager) Apply(ctx context.Context) (*Session, error) {
	if m == nil {
		return nil, ErrNilProvider
	}
	return runManager(ctx, m)
}

func runManager(ctx context.Context, manager *Manager) (*Session, error) {
	handler, ok := modeHandlers[manager.mode]
	if !ok {
		return nil, contracts.ErrInvalidDDLMode
	}
	if err := handler(ctx, manager); err != nil {
		return nil, err
	}
	return sessionForMode(manager), nil
}

func sessionForMode(manager *Manager) *Session {
	if manager.mode == modeCreateDrop {
		return newSignalSession(func(ctx context.Context) error {
			return dropTablesInTx(ctx, manager)
		}, nil, nil)
	}
	return newSession(nil)
}
