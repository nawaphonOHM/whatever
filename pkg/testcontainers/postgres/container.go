// Package postgres provides public PostgreSQL Testcontainers utilities.
package postgres

import internal "github.com/nawaphonOHM/whatever/v3/internal/testcontainers/postgres"

type Container = internal.Container
type Option = internal.Option
type Options = internal.Options

const (
	DefaultImage = internal.DefaultImage
	DefaultPort  = internal.DefaultPort
)

var (
	ErrNilContainer        = internal.ErrNilContainer
	ErrContainerNotRunning = internal.ErrContainerNotRunning
)
