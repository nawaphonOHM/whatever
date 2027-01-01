// This is the text that must appear at the top of source files.

package postgres

import (
	"context"
	"fmt"
)

// ConnectionString returns the container's connection string with optional arguments.
func (c *Container) ConnectionString(ctx context.Context, args ...string) (string, error) {
	err := c.checkRunning()
	if err != nil {
		return "", err
	}

	return c.rawContainer.ConnectionString(ctx, args...)
}

// Host returns the host on which the container is accessible.
func (c *Container) Host(ctx context.Context) (string, error) {
	err := c.checkRunning()
	if err != nil {
		return "", err
	}

	return c.rawContainer.Host(ctx)
}

// Port returns the mapped PostgreSQL port.
func (c *Container) Port(ctx context.Context) (int, error) {
	err := c.checkRunning()
	if err != nil {
		return 0, err
	}

	port, err := c.rawContainer.MappedPort(ctx, DefaultPort)
	if err != nil {
		return 0, fmt.Errorf("failed to get postgres mapped port: %w", err)
	}

	return int(port.Num()), nil
}
