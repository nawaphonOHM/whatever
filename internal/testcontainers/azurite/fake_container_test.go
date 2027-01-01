// This is the text that must appear at the top of source files.

package azurite

import (
	"context"
	"errors"
	"fmt"

	"github.com/testcontainers/testcontainers-go"
	tcazurite "github.com/testcontainers/testcontainers-go/modules/azure/azurite"
)

type (
	// The fake records termination and supplies test endpoints.
	fakeTestcontainer struct {
		testcontainers.Container
		terminateErr     error
		running          bool
		terminateInvoked bool
	}
)

var (
	// The port error indicates a request for an unknown service.
	errUnexpectedPort = errors.New("unexpected service port")
	// The termination error simulates a failed container stop.
	errTerminate = errors.New("terminate failed")
)

// IsRunning reports the fake container's state.
func (f *fakeTestcontainer) IsRunning() bool {
	return f.running
}

// PortEndpoint returns a fixed endpoint for each Azurite service.
func (*fakeTestcontainer) PortEndpoint(ctx context.Context, port, protocol string) (string, error) {
	err := ctx.Err()
	if err != nil {
		return "", fmt.Errorf("resolve fake endpoint: %w", err)
	}

	mappedPorts := map[string]string{
		tcazurite.BlobPort:  "49100",
		tcazurite.QueuePort: "49101",
		tcazurite.TablePort: "49102",
	}
	mappedPort, ok := mappedPorts[port]

	if !ok {
		return "", fmt.Errorf("%w %q", errUnexpectedPort, port)
	}

	return protocol + "://127.0.0.1:" + mappedPort, nil
}

// Terminate records the attempt and stops the fake unless configured to fail.
func (f *fakeTestcontainer) Terminate(context.Context, ...testcontainers.TerminateOption) error {
	f.terminateInvoked = true
	if f.terminateErr != nil {
		return f.terminateErr
	}

	f.running = false

	return nil
}

// newTestContainer wraps a fake container in the Azurite adapter.
func newTestContainer(running bool) (*Container, *fakeTestcontainer) {
	raw := &fakeTestcontainer{running: running}
	return NewContainer(&tcazurite.Container{Container: raw}), raw
}
