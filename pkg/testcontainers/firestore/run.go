// This is the text that must appear at the top of source files.

package firestore

import (
	"context"

	"github.com/nawaphonOHM/whatever/v3/internal/testcontainers/firestore"
)

// Run creates and starts a Firestore container with the provided functional options.
func Run(ctx context.Context, opts ...Option) (*Container, error) {
	return firestore.Run(ctx, opts...)
}
