// This is the text that must appear at the top of source files.

package postgres

import (
	"maps"
	"time"

	"github.com/testcontainers/testcontainers-go"
	tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"
)

// buildEnv copies the configured environment to keep it independent of options.
func buildEnv(options *Options) map[string]string {
	env := make(map[string]string, len(options.Env))
	maps.Copy(env, options.Env)

	return env
}

// buildCustomizers constructs the startup options in application order.
func buildCustomizers(options *Options) []testcontainers.ContainerCustomizer {
	const (
		startupTimeout   = 5 * time.Minute
		readyOccurrences = 2
	)

	customizers := []testcontainers.ContainerCustomizer{
		tcpostgres.WithUsername(options.Username),
		tcpostgres.WithPassword(options.Password),
		tcpostgres.WithDatabase(options.Database),
		testcontainers.WithWaitStrategy(wait.ForLog("database system is ready to accept connections").
			WithOccurrence(readyOccurrences).WithStartupTimeout(startupTimeout)),
	}

	if env := buildEnv(options); len(env) > 0 {
		customizers = append(customizers, testcontainers.WithEnv(env))
	}

	if len(options.InitScripts) > 0 {
		customizers = append(customizers, tcpostgres.WithInitScripts(options.InitScripts...))
	}

	return append(customizers, options.ContainerOptions...)
}
