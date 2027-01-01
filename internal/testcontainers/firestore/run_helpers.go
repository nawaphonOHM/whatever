// This is the text that must appear at the top of source files.

package firestore

import (
	"maps"

	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/gcloud/firestore"
)

// projectIDCustomizers returns a project ID customizer when configured.
func projectIDCustomizers(o *Options) []testcontainers.ContainerCustomizer {
	if o.ProjectID == "" {
		return nil
	}

	return []testcontainers.ContainerCustomizer{firestore.WithProjectID(o.ProjectID)}
}

// datastoreModeCustomizers returns a datastore mode customizer when configured.
func datastoreModeCustomizers(o *Options) []testcontainers.ContainerCustomizer {
	if !o.DatastoreMode {
		return nil
	}

	return []testcontainers.ContainerCustomizer{firestore.WithDatastoreMode()}
}

// buildEnvMap creates the merged environment map.
func buildEnvMap(o *Options) map[string]string {
	if len(o.Env) == 0 {
		return nil
	}

	env := make(map[string]string, len(o.Env))
	maps.Copy(env, o.Env)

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

// buildCustomizers converts Options into a slice of testcontainers customizers.
func buildCustomizers(options *Options) []testcontainers.ContainerCustomizer {
	project := projectIDCustomizers(options)
	datastore := datastoreModeCustomizers(options)
	env := envCustomizers(options)
	count := len(project) + len(datastore) + len(env) + len(options.ContainerOptions)

	if count == 0 {
		return nil
	}

	list := append(make([]testcontainers.ContainerCustomizer, 0, count), project...)

	list = append(list, datastore...)
	list = append(list, env...)

	return append(list, options.ContainerOptions...)
}
