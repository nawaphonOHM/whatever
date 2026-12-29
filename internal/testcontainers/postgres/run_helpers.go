package postgres

import (
	"maps"
	"time"

	"github.com/testcontainers/testcontainers-go"
	tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"
)

const postgresStartupTimeout = 5 * time.Minute

func buildEnv(options *Options) map[string]string {
	env := make(map[string]string, len(options.Env))
	maps.Copy(env, options.Env)
	return env
}

func buildCustomizers(options *Options) []testcontainers.ContainerCustomizer {
	customizers := []testcontainers.ContainerCustomizer{
		tcpostgres.WithUsername(options.Username),
		tcpostgres.WithPassword(options.Password),
		tcpostgres.WithDatabase(options.Database),
		testcontainers.WithWaitStrategy(wait.ForLog("database system is ready to accept connections").
			WithOccurrence(2).WithStartupTimeout(postgresStartupTimeout)),
	}
	if env := buildEnv(options); len(env) > 0 {
		customizers = append(customizers, testcontainers.WithEnv(env))
	}
	if len(options.InitScripts) > 0 {
		customizers = append(customizers, tcpostgres.WithInitScripts(options.InitScripts...))
	}
	return append(customizers, options.ContainerOptions...)
}
