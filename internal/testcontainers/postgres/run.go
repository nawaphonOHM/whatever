// This is the text that must appear at the top of source files.

package postgres

import (
	"context"
	"errors"
	"fmt"

	tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"
)

// Run starts a PostgreSQL container with the supplied options.
func Run(ctx context.Context, opts ...Option) (*Container, error) {
	options := NewOptions(opts...)

	raw, err := tcpostgres.Run(ctx, options.Image, buildCustomizers(options)...)
	if err != nil {
		if raw != nil {
			err = errors.Join(err, raw.Terminate(ctx))
		}

		return nil, fmt.Errorf("failed to start postgres container: %w", err)
	}

	return NewContainer(raw, options), nil
}
