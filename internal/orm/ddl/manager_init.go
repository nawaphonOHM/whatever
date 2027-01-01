// This is the text that must appear at the top of source files.

package ddl

import (
	"fmt"
	"reflect"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

// validateManagerInputs checks the provider and tables before parsing the DDL mode.
func validateManagerInputs(
	provider contracts.Provider, mode contracts.DDLMode, tables []contracts.TableSchema,
) (contracts.DDLMode, error) {
	if nilValue(provider) {
		return "", ErrNilProvider
	}

	err := validateTables(tables)
	if err != nil {
		return "", err
	}

	return contracts.ParseDDLMode(string(mode))
}

// validateTables requires at least one non-nil table schema.
func validateTables(tables []contracts.TableSchema) error {
	if len(tables) == 0 {
		return ErrNoTables
	}

	return validateTableValues(tables)
}

// validateTableValues rejects nil table schemas, including typed nil pointers.
func validateTableValues(tables []contracts.TableSchema) error {
	for _, table := range tables {
		if nilValue(table) {
			return fmt.Errorf("nil table schema: %w", contracts.ErrInvalidInstance)
		}
	}

	return nil
}

// initializeProvider loads only the provider components required by the mode.
func initializeProvider(manager *Manager, provider contracts.Provider) error {
	if manager.mode == modeNone {
		return nil
	}

	err := initializeExecutorAndDialect(manager, provider)
	if err != nil {
		return err
	}

	return initializeInspector(manager, provider)
}

// initializeExecutorAndDialect checks the provider's executor and dialect.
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

// initializeInspector loads an inspector only for modes that inspect tables.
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

// requiresInspector reports whether the mode compares the existing schema.
func requiresInspector(mode managerMode) bool {
	return mode == modeValidate || mode == modeUpdate
}

// nilValue detects nil interfaces and interfaces containing nil pointers.
func nilValue(value any) bool {
	if value == nil {
		return true
	}

	reflectValue := reflect.ValueOf(value)

	return reflectValue.Kind() == reflect.Pointer && reflectValue.IsNil()
}
