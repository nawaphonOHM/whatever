package crud

import (
	"errors"
	"reflect"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

type fakeRow struct {
	columns []string
	values  []any
}

func (r fakeRow) Columns() []string { return r.columns }

func (r fakeRow) Scan(dest ...any) error {
	if err := validateScanTargets(dest, len(r.values)); err != nil {
		return err
	}
	return scanFakeValues(dest, r.values)
}

func scanFakeRows(rows []fakeRow, each func(contracts.Row) error) error {
	for _, row := range rows {
		if err := each(row); err != nil {
			return err
		}
	}
	return nil
}

func validateScanTargets(dest []any, valueCount int) error {
	if err := validateScanCount(dest, valueCount); err != nil {
		return err
	}
	return validateScanPointers(dest)
}

func validateScanCount(dest []any, valueCount int) error {
	if len(dest) != valueCount {
		return errors.New("scan target count mismatch")
	}
	return nil
}

func validateScanPointers(dest []any) error {
	for _, target := range dest {
		if !isScanPointer(target) {
			return errors.New("scan target is not a pointer")
		}
	}
	return nil
}

func isScanPointer(target any) bool {
	value := reflect.ValueOf(target)
	return value.Kind() == reflect.Pointer && !value.IsNil()
}

func scanFakeValues(dest, values []any) error {
	for i, target := range dest {
		reflect.ValueOf(target).Elem().Set(reflect.ValueOf(values[i]))
	}
	return nil
}
