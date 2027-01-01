// This is the text that must appear at the top of source files.

package firestore

import (
	"context"
	"fmt"
)

// URI returns the URI string (host:port) for the running Firestore container.
func (ct *Container) URI(ctx context.Context) (string, error) {
	err := ct.checkRunning()
	if err != nil {
		return "", err
	}

	if uri := ct.rawContainer.URI(); uri != "" {
		return uri, nil
	}

	return ct.rawContainer.PortEndpoint(ctx, DefaultPort, "")
}

// Host returns the host IP or hostname where the Firestore container is accessible.
func (ct *Container) Host(ctx context.Context) (string, error) {
	err := ct.checkRunning()
	if err != nil {
		return "", err
	}

	return ct.rawContainer.Host(ctx)
}

// Port returns the mapped external host port for the Firestore container.
func (ct *Container) Port(ctx context.Context) (int, error) {
	err := ct.checkRunning()
	if err != nil {
		return 0, err
	}

	p, err := ct.rawContainer.MappedPort(ctx, DefaultPort)
	if err != nil {
		return 0, fmt.Errorf("failed to get mapped port: %w", err)
	}

	return int(p.Num()), nil
}
