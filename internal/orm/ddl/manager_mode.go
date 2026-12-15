package ddl

import "github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"

type managerMode uint8

const (
	modeNone managerMode = iota
	modeValidate
	modeUpdate
	modeCreate
	modeCreateDrop
)

var managerModes = map[contracts.DDLMode]managerMode{
	contracts.DDLNone:       modeNone,
	contracts.DDLValidate:   modeValidate,
	contracts.DDLUpdate:     modeUpdate,
	contracts.DDLCreate:     modeCreate,
	contracts.DDLCreateDrop: modeCreateDrop,
}

func managerModeFor(mode contracts.DDLMode) managerMode { return managerModes[mode] }
