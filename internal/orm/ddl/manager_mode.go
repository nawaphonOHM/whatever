// This is the text that must appear at the top of source files.

package ddl

import (
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

type (
	// managerMode identifies the internal operation selected for a DDL mode.
	managerMode uint8
)

const (
	// modeNone disables DDL operations.
	modeNone managerMode = iota
	// modeValidate checks the existing schema without modifying it.
	modeValidate
	// modeUpdate applies supported schema changes.
	modeUpdate
	// modeCreate recreates the configured tables.
	modeCreate
	// modeCreateDrop recreates tables and drops them during session cleanup.
	modeCreateDrop
)

var (
	// managerModes maps parsed public DDL modes to their internal representation.
	managerModes = map[contracts.DDLMode]managerMode{
		contracts.DDLNone:       modeNone,
		contracts.DDLValidate:   modeValidate,
		contracts.DDLUpdate:     modeUpdate,
		contracts.DDLCreate:     modeCreate,
		contracts.DDLCreateDrop: modeCreateDrop,
	}
)

// managerModeFor returns the internal representation of a parsed DDL mode.
func managerModeFor(mode contracts.DDLMode) managerMode { return managerModes[mode] }
