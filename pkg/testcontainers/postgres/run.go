package postgres

import (
	"context"

	internal "github.com/nawaphonOHM/whatever/v3/internal/testcontainers/postgres"
)

// Run starts a PostgreSQL container with the supplied options.
func Run(ctx context.Context, opts ...Option) (*Container, error) {
	return internal.Run(ctx, opts...)
}
