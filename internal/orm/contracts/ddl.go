package contracts

import (
	"errors"
	"fmt"
	"strings"
)

// DDLMode selects the schema action applied during startup.
type DDLMode string

const (
	DDLNone       DDLMode = "none"
	DDLValidate   DDLMode = "validate"
	DDLUpdate     DDLMode = "update"
	DDLCreate     DDLMode = "create"
	DDLCreateDrop DDLMode = "create-drop"
)

var ErrInvalidDDLMode = errors.New("orm invalid DDL mode")

// ParseDDLMode validates and normalizes a DDL mode value.
func ParseDDLMode(value string) (DDLMode, error) {
	mode := DDLMode(strings.ToLower(strings.TrimSpace(value)))
	switch mode {
	case DDLNone, DDLValidate, DDLUpdate, DDLCreate, DDLCreateDrop:
		return mode, nil
	default:
		return "", fmt.Errorf("%w: %q", ErrInvalidDDLMode, value)
	}
}
