package firestore

import (
	"context"
)

// Terminate stops and removes the running Firestore container.
func (ct *Container) Terminate(ctx context.Context) error {
	err := ct.checkRunning()
	if err != nil {
		return err
	}

	return ct.rawContainer.Terminate(ctx)
}
