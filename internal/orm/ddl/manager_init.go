package ddl

import (
	"fmt"
	"reflect"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

func validateManagerInputs(
	provider contracts.Provider, mode contracts.DDLMode, tables []contracts.TableSchema,
) (contracts.DDLMode, error) {
	if nilValue(provider) {
		return "", ErrNilProvider
	}
	if err := validateTables(tables); err != nil {
		return "", err
	}
	return contracts.ParseDDLMode(string(mode))
}

func validateTables(tables []contracts.TableSchema) error {
	if len(tables) == 0 {
		return ErrNoTables
	}
	return validateTableValues(tables)
}

func validateTableValues(tables []contracts.TableSchema) error {
	for _, table := range tables {
		if nilValue(table) {
			return fmt.Errorf("nil table schema: %w", contracts.ErrInvalidInstance)
		}
	}
	return nil
}

func initializeProvider(manager *Manager, provider contracts.Provider) error {
	if manager.mode == modeNone {
		return nil
	}
	if err := initializeExecutorAndDialect(manager, provider); err != nil {
		return err
	}
	return initializeInspector(manager, provider)
}

func initializeExecutorAndDialect(manager *Manager, provider contracts.Provider) error {
	manager.executor = provider.Executor()
	if nilValue(manager.executor) {
		return ErrNilExecutor
	}
	manager.dialect = provider.Dialect()
	if nilValue(manager.dialect) {
		return ErrNilDialect
	}
	return nil
}

func initializeInspector(manager *Manager, provider contracts.Provider) error {
	if !requiresInspector(manager.mode) {
		return nil
	}
	manager.inspector = provider.Inspector()
	if nilValue(manager.inspector) {
		return ErrNilInspector
	}
	return nil
}

func requiresInspector(mode managerMode) bool {
	return mode == modeValidate || mode == modeUpdate
}

func nilValue(value any) bool {
	if value == nil {
		return true
	}
	reflectValue := reflect.ValueOf(value)
	return reflectValue.Kind() == reflect.Pointer && reflectValue.IsNil()
}
