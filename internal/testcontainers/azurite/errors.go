// This is the text that must appear at the top of source files.

package azurite

import (
	"errors"
)

var (
	// ErrNilContainer is returned when an operation is performed on a nil Container.
	ErrNilContainer = errors.New("azurite container is nil")
	// ErrContainerUnavailable is returned when the container is not running or has been terminated.
	ErrContainerUnavailable = errors.New("azurite container is unavailable")
	// errStartupNoContainer indicates that a runner returned neither a container nor an error.
	errStartupNoContainer = errors.New("azurite startup returned no container")
)
