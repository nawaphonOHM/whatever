// This is the text that must appear at the top of source files.

package fieldmap

import (
	"fmt"
	"reflect"
	"regexp"
	"strings"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

const (
	// fieldErrorFormat preserves the sentinel error while identifying the field.
	fieldErrorFormat = "%w: %s"
)

var (
	// identifierPattern restricts database column names to simple identifiers.
	identifierPattern = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)
	// columnTagErrors identifies empty and explicitly ignored database tags.
	columnTagErrors = map[string]error{
		"": contracts.ErrMissingDBTag, "-": contracts.ErrIgnoredField,
	}
)

// Column returns the validated db tag name of an exported struct field.
func Column(field reflect.StructField) (string, error) {
	if field.PkgPath != "" {
		return "", fmt.Errorf(fieldErrorFormat, contracts.ErrUnexportedField, field.Name)
	}

	tag, ok := field.Tag.Lookup("db")
	if !ok {
		return "", fmt.Errorf(fieldErrorFormat, contracts.ErrMissingDBTag, field.Name)
	}

	column, _, _ := strings.Cut(tag, ",")

	return validateColumn(field.Name, column)
}

// validateColumn checks tag contents and identifier syntax for a field.
func validateColumn(fieldName, column string) (string, error) {
	err := validateColumnTag(column)
	if err != nil {
		return "", fmt.Errorf(fieldErrorFormat, err, fieldName)
	}

	if !identifierPattern.MatchString(column) {
		return "", fmt.Errorf(fieldErrorFormat, contracts.ErrInvalidDBTag, fieldName)
	}

	return column, nil
}

// validateColumnTag identifies missing and explicitly ignored column tags.
func validateColumnTag(column string) error {
	return columnTagErrors[column]
}
