package postgres

import (
	"context"

	internal "github.com/nawaphonOHM/whatever/v3/internal/testcontainers/postgres"
)

func Run(ctx context.Context, opts ...Option) (*Container, error) {
	return internal.Run(ctx, opts...)
}
