// This is the text that must appear at the top of source files.

package crud

import (
	"context"
)

// Update writes the non-key fields of instance using its primary key in a transaction.
func (repo *Repository[T]) Update(ctx context.Context, instance T) error {
	query, args, err := buildUpdate(repo.metadata, repo.dialect, instance)
	if err != nil {
		return err
	}

	_, err = repo.execWrite(ctx, query, args...)

	return err
}
