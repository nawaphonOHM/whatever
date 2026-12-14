package crud

import (
	"context"
	"reflect"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/fieldmap"
)

func (r *Repository[T]) scanRows(ctx context.Context, query string, args []any) ([]T, error) {
	var records []T
	err := r.executor.Query(ctx, query, args, func(row contracts.Row) error {
		return appendScannedRecord(&records, row)
	})
	return records, err
}

func appendScannedRecord[T contracts.TypedTable](records *[]T, row contracts.Row) error {
	record, err := newRecord[T]()
	if err != nil {
		return err
	}
	return scanRecord(records, record, row)
}

func scanRecord[T contracts.TypedTable](records *[]T, record T, row contracts.Row) error {
	targets, err := fieldmap.ScanTargets(record, row)
	if err != nil {
		return err
	}
	if err := row.Scan(targets...); err != nil {
		return err
	}
	*records = append(*records, record)
	return nil
}

func newRecord[T contracts.TypedTable]() (T, error) {
	var zero T
	typeOf := reflect.TypeFor[T]()
	if err := validateRecordType(typeOf); err != nil {
		return zero, err
	}
	instance := reflect.New(typeOf.Elem()).Interface()
	record, ok := instance.(T)
	if !ok {
		return zero, contracts.ErrNotStructPointer
	}
	return record, nil
}

func validateRecordType(typeOf reflect.Type) error {
	if typeOf.Kind() != reflect.Pointer {
		return contracts.ErrNotStructPointer
	}
	if typeOf.Elem().Kind() != reflect.Struct {
		return contracts.ErrNotStructPointer
	}
	return nil
}
