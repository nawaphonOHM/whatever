// This is the text that must appear at the top of source files.

package postgres

import (
	"context"

	internal "github.com/nawaphonOHM/whatever/v3/internal/testcontainers/postgres"
)

// Run starts a PostgreSQL container with the supplied options.
func Run(ctx context.Context, opts ...Option) (*Container, error) {
	return internal.Run(ctx, opts...)
}
