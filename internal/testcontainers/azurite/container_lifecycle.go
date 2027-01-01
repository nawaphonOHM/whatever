// This is the text that must appear at the top of source files.

package azurite

import (
	"context"
	"fmt"
)

// Terminate stops and removes the running Azurite container.
func (ct *Container) Terminate(ctx context.Context) error {
	if ct == nil {
		return ErrNilContainer
	}

	ct.mu.Lock()
	defer ct.mu.Unlock()

	err := ct.checkRunningLocked()
	if err != nil {
		return err
	}

	return ct.terminateLocked(ctx)
}

// terminateLocked stops the underlying container while the caller holds the lock.
func (ct *Container) terminateLocked(ctx context.Context) error {
	err := ct.rawContainer.Terminate(ctx)
	if err != nil {
		return fmt.Errorf("failed to terminate azurite container: %w", err)
	}

	ct.terminated = true

	return nil
}
