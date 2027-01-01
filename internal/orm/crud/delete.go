// This is the text that must appear at the top of source files.

package crud

import (
	"context"
)

// DeleteByKey deletes records matching the primary key values in probe and returns the affected count.
func (repo *Repository[T]) DeleteByKey(ctx context.Context, probe T) (int64, error) {
	values, err := repo.mapping.Values(probe)
	if err != nil {
		return 0, err
	}

	query, args, err := buildDelete(repo.metadata, repo.dialect, values)
	if err != nil {
		return 0, err
	}

	return repo.execWrite(ctx, query, args...)
}
