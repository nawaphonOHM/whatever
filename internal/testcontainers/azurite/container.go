// This is the text that must appear at the top of source files.

// Package azurite provides a reusable Testcontainers wrapper for Azurite.
package azurite

import (
	"context"
	"sync"

	tcazurite "github.com/testcontainers/testcontainers-go/modules/azure/azurite"
)

type (
	// Container wraps a running Azurite Testcontainer and provides service endpoints.
	Container struct {
		rawContainer *tcazurite.Container
		mu           sync.RWMutex
		terminated   bool
	}
)

// NewContainer creates a Container wrapping an Azurite Testcontainer.
func NewContainer(raw *tcazurite.Container) *Container {
	return &Container{rawContainer: raw}
}

// checkRunningLocked checks availability while the caller holds the lock.
func (ct *Container) checkRunningLocked() error {
	if ct.terminated || !ct.rawContainerIsRunning() {
		return ErrContainerUnavailable
	}

	return nil
}

// rawContainerIsRunning checks whether the underlying container is running.
func (ct *Container) rawContainerIsRunning() bool {
	if ct.rawContainer == nil {
		return false
	}

	if ct.rawContainer.Container == nil {
		return false
	}

	return ct.rawContainer.IsRunning()
}

// serviceURL resolves an endpoint while protecting the container lifecycle.
func (ct *Container) serviceURL(
	ctx context.Context,
	endpoint func(*tcazurite.Container, context.Context) (string, error),
) (string, error) {
	// Resolve the endpoint only while the container remains available.
	if ct == nil {
		return "", ErrNilContainer
	}

	ct.mu.RLock()
	defer ct.mu.RUnlock()

	err := ct.checkRunningLocked()
	if err != nil {
		return "", err
	}

	return endpoint(ct.rawContainer, ctx)
}

// BlobServiceURL returns the mapped Blob service endpoint.
func (ct *Container) BlobServiceURL(ctx context.Context) (string, error) {
	return ct.serviceURL(ctx, func(raw *tcazurite.Container, ctx context.Context) (string, error) {
		return raw.BlobServiceURL(ctx)
	})
}

// QueueServiceURL returns the mapped Queue service endpoint.
func (ct *Container) QueueServiceURL(ctx context.Context) (string, error) {
	return ct.serviceURL(ctx, func(raw *tcazurite.Container, ctx context.Context) (string, error) {
		return raw.QueueServiceURL(ctx)
	})
}

// TableServiceURL returns the mapped Table service endpoint.
func (ct *Container) TableServiceURL(ctx context.Context) (string, error) {
	return ct.serviceURL(ctx, func(raw *tcazurite.Container, ctx context.Context) (string, error) {
		return raw.TableServiceURL(ctx)
	})
}

// RawContainer returns the underlying Azurite Testcontainer.
func (ct *Container) RawContainer() *tcazurite.Container {
	if ct == nil {
		return nil
	}

	ct.mu.RLock()
	defer ct.mu.RUnlock()

	return ct.rawContainer
}
