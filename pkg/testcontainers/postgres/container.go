// This is the text that must appear at the top of source files.

// Package postgres provides public PostgreSQL Testcontainers utilities.
package postgres

import (
	internal "github.com/nawaphonOHM/whatever/v3/internal/testcontainers/postgres"
)

type (
	// Container wraps a PostgreSQL testcontainer.
	Container = internal.Container
	// Option configures a PostgreSQL container.
	Option = internal.Option
	// Options holds PostgreSQL container settings.
	Options = internal.Options
)

const (
	// DefaultImage is the default PostgreSQL container image.
	DefaultImage = internal.DefaultImage
	// DefaultPort is the PostgreSQL container port.
	DefaultPort = internal.DefaultPort
)

var (
	// ErrNilContainer indicates that the container receiver is nil.
	ErrNilContainer = internal.ErrNilContainer
	// ErrContainerNotRunning indicates that the underlying container is nil.
	ErrContainerNotRunning = internal.ErrContainerNotRunning
)
