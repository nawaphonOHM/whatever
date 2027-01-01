// This is the text that must appear at the top of source files.

package firestore

import (
	"github.com/testcontainers/testcontainers-go/modules/gcloud/firestore"
)

type (
	// Container wraps a running Firestore Testcontainer and provides connection utilities.
	Container struct {
		rawContainer  *firestore.Container
		projectID     string
		datastoreMode bool
	}
)

// NewContainer creates a new Container wrapping a Firestore testcontainer with options.
func NewContainer(raw *firestore.Container, opts *Options) *Container {
	resolved := opts
	if resolved == nil {
		resolved = DefaultOptions()
	}

	return &Container{
		rawContainer:  raw,
		projectID:     resolved.ProjectID,
		datastoreMode: resolved.DatastoreMode,
	}
}

// checkRunning verifies that the receiver and underlying container are not nil.
func (ct *Container) checkRunning() error {
	if ct == nil {
		return ErrNilContainer
	}

	if ct.rawContainer == nil {
		return ErrContainerNotRunning
	}

	return nil
}

// ProjectID returns the configured project ID.
func (ct *Container) ProjectID() string {
	if ct == nil {
		return ""
	}

	if ct.rawContainer != nil {
		return ct.rawContainer.ProjectID()
	}

	return ct.projectID
}

// DatastoreMode returns whether the container is running in datastore mode.
func (ct *Container) DatastoreMode() bool {
	if ct == nil {
		return false
	}

	return ct.datastoreMode
}

// RawContainer returns the underlying Firestore container instance.
func (ct *Container) RawContainer() *firestore.Container {
	if ct == nil {
		return nil
	}

	return ct.rawContainer
}
