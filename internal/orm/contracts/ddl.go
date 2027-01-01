// This is the text that must appear at the top of source files.

package contracts

import (
	"errors"
	"fmt"
	"strings"
)

type (
	// DDLMode selects the schema action applied during startup.
	DDLMode string
)

const (
	// DDLNone leaves the database schema unchanged.
	DDLNone DDLMode = "none"
	// DDLValidate checks the schema without changing it.
	DDLValidate DDLMode = "validate"
	// DDLUpdate applies supported schema changes.
	DDLUpdate DDLMode = "update"
	// DDLCreate creates the schema at startup.
	DDLCreate DDLMode = "create"
	// DDLCreateDrop creates the schema at startup and drops it on shutdown.
	DDLCreateDrop DDLMode = "create-drop"
)

var (
	// ErrInvalidDDLMode indicates an unrecognized schema action.
	ErrInvalidDDLMode = errors.New("orm invalid DDL mode")
)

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
