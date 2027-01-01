// This is the text that must appear at the top of source files.

package postgres

import (
	"errors"
)

var (
	// ErrNilClient indicates that the PostgreSQL client or its pool is not initialized.
	ErrNilClient = errors.New("postgres client is not initialized")
)
