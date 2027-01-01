// This is the text that must appear at the top of source files.

package crud

import (
	"context"
	"reflect"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

// scanRows executes a query and collects its rows as records.
func (repo *Repository[T]) scanRows(ctx context.Context, query string, args []any) ([]T, error) {
	var records []T

	err := repo.executor.Query(ctx, query, args, func(row contracts.Row) error {
		return repo.appendScannedRecord(&records, row)
	})

	return records, err
}

// appendScannedRecord scans a row and appends the record to the result slice.
func (repo *Repository[T]) appendScannedRecord(records *[]T, row contracts.Row) error {
	record, err := repo.scanRecord(row)
	if err != nil {
		return err
	}

	*records = append(*records, record)

	return nil
}

// scanRecord allocates a record and scans the row into it.
func (repo *Repository[T]) scanRecord(row contracts.Row) (T, error) {
	var zero T

	record, err := repo.newRecord()
	if err != nil {
		return zero, err
	}

	return repo.scanIntoRecord(record, row)
}

// scanIntoRecord maps the row's columns to fields of an existing record and scans them.
func (repo *Repository[T]) scanIntoRecord(record T, row contracts.Row) (T, error) {
	var zero T

	instance := reflect.ValueOf(record)

	targets, err := repo.mapping.ScanTargets(instance.Elem(), row.Columns())
	if err != nil {
		return zero, err
	}

	err = row.Scan(targets...)
	if err != nil {
		return zero, err
	}

	return record, nil
}

// newRecord allocates a pointer to the repository's record type.
func (repo *Repository[T]) newRecord() (T, error) {
	var zero T

	instance := reflect.New(repo.recordType).Interface()
	record, ok := instance.(T)

	if !ok {
		return zero, contracts.ErrNotStructPointer
	}

	return record, nil
}
