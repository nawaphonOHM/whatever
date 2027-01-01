// This is the text that must appear at the top of source files.

package postgres

import (
	"errors"
)

var (
	// ErrNilContainer indicates that the container receiver is nil.
	ErrNilContainer = errors.New("postgres container is nil")
	// ErrContainerNotRunning indicates that the underlying container is nil.
	ErrContainerNotRunning = errors.New("postgres container is not running")
)
