// This is the text that must appear at the top of source files.

package postgres

import (
	"github.com/testcontainers/testcontainers-go"

	internal "github.com/nawaphonOHM/whatever/v3/internal/testcontainers/postgres"
)

// DefaultOptions returns the default container settings.
func DefaultOptions() *Options { return internal.DefaultOptions() }

// NewOptions applies opts to the default settings.
func NewOptions(opts ...Option) *Options { return internal.NewOptions(opts...) }

// WithImage sets the container image.
func WithImage(image string) Option { return internal.WithImage(image) }

// WithUsername sets the PostgreSQL username.
func WithUsername(username string) Option { return internal.WithUsername(username) }

// WithPassword sets the PostgreSQL password.
func WithPassword(password string) Option { return internal.WithPassword(password) }

// WithDatabase sets the default database.
func WithDatabase(database string) Option { return internal.WithDatabase(database) }

// WithEnv adds an environment variable to the container.
func WithEnv(key, value string) Option { return internal.WithEnv(key, value) }

// WithInitScripts appends initialization scripts in execution order.
func WithInitScripts(paths ...string) Option { return internal.WithInitScripts(paths...) }

// WithContainerOptions appends non-nil testcontainers customizers.
func WithContainerOptions(opts ...testcontainers.ContainerCustomizer) Option {
	return internal.WithContainerOptions(opts...)
}
