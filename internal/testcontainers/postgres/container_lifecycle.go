package postgres

import "context"

func (c *Container) Terminate(ctx context.Context) error {
	if err := c.checkRunning(); err != nil {
		return err
	}
	return c.rawContainer.Terminate(ctx)
}
