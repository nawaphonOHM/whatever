package postgres

import (
	"context"
)

// Terminate removes the underlying container.
func (c *Container) Terminate(ctx context.Context) error {
	err := c.checkRunning()
	if err != nil {
		return err
	}

	return c.rawContainer.Terminate(ctx)
}
