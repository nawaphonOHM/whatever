//go:build testcontainers

package orm_test

import (
	"context"
	"strconv"
	"testing"
	"time"

	"github.com/nawaphonOHM/whatever/v3/pkg/orm"
	pgcontainer "github.com/nawaphonOHM/whatever/v3/pkg/testcontainers/postgres"
)

const integrationStartupTimeout = 2 * time.Minute

func startIntegrationClient(t *testing.T) (context.Context, *orm.Client) {
	return startIntegrationClientWithOptions(t)
}

func startDDMIntegrationClient(t *testing.T) (context.Context, *orm.Client) {
	return startIntegrationClientWithOptions(t,
		pgcontainer.WithImage("postgres:18-alpine"),
		pgcontainer.WithInitScripts("testdata/interest_ddm.sql"),
	)
}

func startIntegrationClientWithOptions(
	t *testing.T, options ...pgcontainer.Option,
) (context.Context, *orm.Client) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), integrationStartupTimeout)
	container := startPostgresContainer(t, ctx, cancel, options...)
	t.Cleanup(func() { terminatePostgresContainer(t, container, cancel) })
	setConnectionEnvironment(t, ctx, container)
	client := connectPostgresClient(t, ctx)
	t.Cleanup(client.Close)
	return ctx, client
}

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

func terminatePostgresContainer(
	t *testing.T, container *pgcontainer.Container, cancel context.CancelFunc,
) {
	if err := container.Terminate(context.Background()); err != nil {
		t.Error(err)
	}
	cancel()
}

func setConnectionEnvironment(t *testing.T, ctx context.Context, container *pgcontainer.Container) {
	t.Helper()
	host, port := postgresAddress(t, ctx, container)
	t.Setenv("OHM9996_POSTGRES_HOST", host)
	t.Setenv("OHM9996_POSTGRES_PORT", strconv.Itoa(port))
	setPostgresCredentials(t, container)
	t.Setenv("OHM9996_POSTGRES_SSL_MODE", "disable")
}

func postgresAddress(t *testing.T, ctx context.Context, container *pgcontainer.Container) (string, int) {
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

func setPostgresCredentials(t *testing.T, container *pgcontainer.Container) {
	t.Setenv("OHM9996_POSTGRES_DATABASE", container.Database())
	t.Setenv("OHM9996_POSTGRES_USERNAME", container.Username())
	t.Setenv("OHM9996_POSTGRES_PASSWORD", container.Password())
}

func connectPostgresClient(t *testing.T, ctx context.Context) *orm.Client {
	client, err := orm.Connect(ctx)
	if err != nil {
		t.Fatal(err)
	}
	return client
}
