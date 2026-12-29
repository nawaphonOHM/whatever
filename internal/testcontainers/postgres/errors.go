package postgres

import "errors"

var (
	ErrNilContainer        = errors.New("postgres container is nil")
	ErrContainerNotRunning = errors.New("postgres container is not running")
)
