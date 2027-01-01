//go:build testcontainers

// This is the text that must appear at the top of source files.

package orm_test

import (
	"context"
	"strconv"
	"testing"
	"time"

	"github.com/nawaphonOHM/whatever/v3/pkg/orm"
	pgcontainer "github.com/nawaphonOHM/whatever/v3/pkg/testcontainers/postgres"
)

const (
	// integrationStartupTimeout bounds container startup and test operations.
	integrationStartupTimeout = 2 * time.Minute
)

// startIntegrationClient starts a PostgreSQL container with default options.
func startIntegrationClient(t *testing.T) (context.Context, *orm.Client) {
	t.Helper()

	return startIntegrationClientWithOptions(t)
}

// startDDMIntegrationClient starts PostgreSQL with the DDM initialization script.
func startDDMIntegrationClient(t *testing.T) (context.Context, *orm.Client) {
	t.Helper()

	return startIntegrationClientWithOptions(t,
		pgcontainer.WithImage("postgres:18-alpine"),
		pgcontainer.WithInitScripts("testdata/interest_ddm.sql"),
	)
}

// startIntegrationClientWithOptions starts a container and connects an ORM client.
func startIntegrationClientWithOptions(t *testing.T, options ...pgcontainer.Option) (context.Context, *orm.Client) {
	t.Helper()

	ctx, cancel := context.WithTimeout(t.Context(), integrationStartupTimeout)
	container := startPostgresContainer(t, ctx, cancel, options...)
	t.Cleanup(func() { terminatePostgresContainer(t, container, cancel) })
	setConnectionEnvironment(t, ctx, container)

	client := connectPostgresClient(t, ctx)
	t.Cleanup(client.Close)

	return ctx, client
}

// startPostgresContainer runs PostgreSQL or fails the test and cancels startup.
func startPostgresContainer(
	t *testing.T, ctx context.Context, cancel context.CancelFunc,
	options ...pgcontainer.Option,
) *pgcontainer.Container {

	t.Helper()

	container, err := pgcontainer.Run(ctx, options...)
	if err != nil {
		cancel()
		t.Fatal(err)
	}

	return container
}

// terminatePostgresContainer removes the container before canceling its context.
func terminatePostgresContainer(t *testing.T, container *pgcontainer.Container, cancel context.CancelFunc) {
	t.Helper()

	err := container.Terminate(context.Background())
	if err != nil {
		t.Error(err)
	}

	cancel()
}

// setConnectionEnvironment configures the ORM to connect to the test container.
func setConnectionEnvironment(t *testing.T, ctx context.Context, container *pgcontainer.Container) {
	t.Helper()

	host, port := postgresAddress(t, ctx, container)
	t.Setenv("OHM9996_POSTGRES_HOST", host)
	t.Setenv("OHM9996_POSTGRES_PORT", strconv.Itoa(port))
	setPostgresCredentials(t, container)
	t.Setenv("OHM9996_POSTGRES_SSL_MODE", "disable")
}

// postgresAddress obtains the container's accessible host and port.
func postgresAddress(t *testing.T, ctx context.Context, container *pgcontainer.Container) (string, int) {
	t.Helper()

	host, err := container.Host(ctx)
	if err != nil {
		t.Fatal(err)
	}

	port, err := container.Port(ctx)
	if err != nil {
		t.Fatal(err)
	}

	return host, port
}

// setPostgresCredentials supplies the container database and credentials to the ORM.
func setPostgresCredentials(t *testing.T, container *pgcontainer.Container) {
	t.Helper()

	t.Setenv("OHM9996_POSTGRES_DATABASE", container.Database())
	t.Setenv("OHM9996_POSTGRES_USERNAME", container.Username())
	t.Setenv("OHM9996_POSTGRES_PASSWORD", container.Password())
}

// connectPostgresClient connects using the configured environment.
func connectPostgresClient(t *testing.T, ctx context.Context) *orm.Client {
	t.Helper()

	client, err := orm.Connect(ctx)
	if err != nil {
		t.Fatal(err)
	}

	return client
}
