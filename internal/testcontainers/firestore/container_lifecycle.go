// This is the text that must appear at the top of source files.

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
