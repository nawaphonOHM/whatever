package fieldmap

import (
	"fmt"
	"reflect"
	"regexp"
	"strings"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

var identifierPattern = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

const fieldErrorFormat = "%w: %s"

var columnTagErrors = map[string]error{
	"": contracts.ErrMissingDBTag, "-": contracts.ErrIgnoredField,
}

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

func validateColumn(fieldName, column string) (string, error) {
	if err := validateColumnTag(column); err != nil {
		return "", fmt.Errorf(fieldErrorFormat, err, fieldName)
	}
	if !identifierPattern.MatchString(column) {
		return "", fmt.Errorf(fieldErrorFormat, contracts.ErrInvalidDBTag, fieldName)
	}
	return column, nil
}

func validateColumnTag(column string) error {
	return columnTagErrors[column]
}
