// This is the text that must appear at the top of source files.

package mongodb

import (
	"context"

	"github.com/nawaphonOHM/whatever/v3/internal/testcontainers/mongodb"
)

// Run creates and starts a MongoDB container with the provided functional options.
func Run(ctx context.Context, opts ...Option) (*Container, error) {
	return mongodb.Run(ctx, opts...)
}
