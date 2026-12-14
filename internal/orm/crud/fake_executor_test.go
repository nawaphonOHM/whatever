package crud

import (
	"context"
	"errors"
	"reflect"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

type fakeExecutor struct {
	query     string
	queryArgs []any
	execs     []string
	execArgs  [][]any
	rows      []fakeRow
	affected  int64
}

func (f *fakeExecutor) Exec(ctx context.Context, query string, args ...any) (int64, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	f.execs = append(f.execs, query)
	f.execArgs = append(f.execArgs, args)
	return f.affected, nil
}

func (f *fakeExecutor) Query(ctx context.Context, query string, args []any, each func(contracts.Row) error) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	f.query = query
	f.queryArgs = args
	return scanFakeRows(f.rows, each)
}

func scanFakeRows(rows []fakeRow, each func(contracts.Row) error) error {
	for _, row := range rows {
		if err := each(row); err != nil {
			return err
		}
	}
	return nil
}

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
