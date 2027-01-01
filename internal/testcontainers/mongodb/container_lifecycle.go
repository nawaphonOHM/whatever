// This is the text that must appear at the top of source files.

package mongodb

import (
	"context"
)

// Terminate stops and removes the running MongoDB container.
func (c *Container) Terminate(ctx context.Context) error {
	err := c.checkRunning()
	if err != nil {
		return err
	}

	return c.rawContainer.Terminate(ctx)
}
