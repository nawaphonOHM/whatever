# PostgreSQL Testcontainers

`pkg/testcontainers/postgres` starts an isolated PostgreSQL container for integration tests.

```go
container, err := postgres.Run(ctx,
	postgres.WithDatabase("app_test"),
	postgres.WithUsername("app"),
	postgres.WithPassword("secret"),
)
if err != nil {
	return err
}
defer container.Terminate(ctx)

dsn, err := container.ConnectionString(ctx, "sslmode=disable")
```

The helper defaults to the `postgres:16-alpine` image, database/user/password `postgres`, and exposes `Host`, `Port`, `Database`, `Username`, `Password`, and `RawContainer` accessors. Use `WithImage`, `WithEnv`, and `WithContainerOptions` to customize the container; tests that require Docker should use the `testcontainers` build tag.

Use `WithInitScripts("testdata/schema.sql")` to copy SQL initialization scripts into the container and execute them during startup. The configured image and credentials are otherwise unchanged.