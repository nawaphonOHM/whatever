package postgres

import (
	"context"
	"fmt"
)

func (c *Container) ConnectionString(ctx context.Context, args ...string) (string, error) {
	if err := c.checkRunning(); err != nil {
		return "", err
	}
	return c.rawContainer.ConnectionString(ctx, args...)
}

func (c *Container) Host(ctx context.Context) (string, error) {
	if err := c.checkRunning(); err != nil {
		return "", err
	}
	return c.rawContainer.Host(ctx)
}

func (c *Container) Port(ctx context.Context) (int, error) {
	if err := c.checkRunning(); err != nil {
		return 0, err
	}
	port, err := c.rawContainer.MappedPort(ctx, DefaultPort)
	if err != nil {
		return 0, fmt.Errorf("failed to get postgres mapped port: %w", err)
	}
	return int(port.Num()), nil
}
