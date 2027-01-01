// This is the text that must appear at the top of source files.

package mongodb

import (
	"maps"

	"github.com/testcontainers/testcontainers-go"
	tcmongodb "github.com/testcontainers/testcontainers-go/modules/mongodb"
)

// authCustomizers returns username and password customizers when configured.
func authCustomizers(options *Options) []testcontainers.ContainerCustomizer {
	var list []testcontainers.ContainerCustomizer

	if options.Username != "" {
		list = append(list, tcmongodb.WithUsername(options.Username))
	}

	if options.Password != "" {
		list = append(list, tcmongodb.WithPassword(options.Password))
	}

	return list
}

// buildEnvMap creates the merged environment map including database initialization.
func buildEnvMap(o *Options) map[string]string {
	env := make(map[string]string)
	maps.Copy(env, o.Env)

	if o.Database != "" {
		env["MONGO_INITDB_DATABASE"] = o.Database
	}

	return env
}

// envCustomizers returns an environment customizer if environment variables exist.
func envCustomizers(o *Options) []testcontainers.ContainerCustomizer {
	env := buildEnvMap(o)
	if len(env) == 0 {
		return nil
	}

	return []testcontainers.ContainerCustomizer{testcontainers.WithEnv(env)}
}

// replicaSetCustomizers returns a replica set customizer if replica set is configured.
func replicaSetCustomizers(o *Options) []testcontainers.ContainerCustomizer {
	if o.ReplicaSet == "" {
		return nil
	}

	return []testcontainers.ContainerCustomizer{tcmongodb.WithReplicaSet(o.ReplicaSet)}
}

// buildCustomizers converts Options into a slice of testcontainers customizers.
func buildCustomizers(options *Options) []testcontainers.ContainerCustomizer {
	auth := authCustomizers(options)
	replicaSet := replicaSetCustomizers(options)
	env := envCustomizers(options)
	count := len(auth) + len(replicaSet) + len(env) + len(options.ContainerOptions)

	if count == 0 {
		return nil
	}

	list := make([]testcontainers.ContainerCustomizer, 0, count)

	list = append(list, auth...)
	list = append(list, replicaSet...)
	list = append(list, env...)

	return append(list, options.ContainerOptions...)
}
