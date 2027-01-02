package crud

import (
	"errors"
	"reflect"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

var (
	// ErrScanTargetCountMismatch reports a fake row destination-count mismatch.
	ErrScanTargetCountMismatch = errors.New("scan target count mismatch")
	// ErrScanTargetNotPointer reports a fake row destination that is not a pointer.
	ErrScanTargetNotPointer = errors.New("scan target is not a pointer")
)

type (
	// fakeRow supplies configured column names and values to scan tests.
	fakeRow struct {
		columns []string
		values  []any
	}
)

// Columns returns the configured column names.
func (r fakeRow) Columns() []string { return r.columns }

// Scan validates the destinations and copies the configured values into them.
func (r fakeRow) Scan(dest ...any) error {
	err := validateScanTargets(dest, len(r.values))
	if err != nil {
		return err
	}

	return scanFakeValues(dest, r.values)
}

// scanFakeRows visits rows in order and stops when the callback returns an error.
func scanFakeRows(rows []fakeRow, each func(contracts.Row) error) error {
	for index := range rows {
		err := each(rows[index])
		if err != nil {
			return err
		}
	}

	return nil
}

// validateScanTargets checks the number and validity of fake row scan destinations.
func validateScanTargets(dest []any, valueCount int) error {
	err := validateScanCount(dest, valueCount)
	if err != nil {
		return err
	}

	return validateScanPointers(dest)
}

// validateScanCount requires one destination per fake row value.
func validateScanCount(dest []any, valueCount int) error {
	if len(dest) != valueCount {
		return ErrScanTargetCountMismatch
	}

	return nil
}

// validateScanPointers requires every destination to be a non-nil pointer.
func validateScanPointers(dest []any) error {
	for _, target := range dest {
		if !isScanPointer(target) {
			return ErrScanTargetNotPointer
		}
	}

	return nil
}

// isScanPointer reports whether target is a non-nil pointer.
func isScanPointer(target any) bool {
	value := reflect.ValueOf(target)
	return value.Kind() == reflect.Pointer && !value.IsNil()
}

// scanFakeValues assigns each configured value to its corresponding destination.
func scanFakeValues(dest, values []any) error {
	for i, target := range dest {
		reflect.ValueOf(target).Elem().Set(reflect.ValueOf(values[i]))
	}

	return nil
}
