// This is the text that must appear at the top of source files.

package azurite

import (
	"maps"

	"github.com/testcontainers/testcontainers-go"
)

// buildCustomizers converts the options into Testcontainers customizers.
func buildCustomizers(options *Options) []testcontainers.ContainerCustomizer {
	var customizers []testcontainers.ContainerCustomizer

	if len(options.Env) > 0 {
		env := make(map[string]string, len(options.Env))
		maps.Copy(env, options.Env)

		customizers = append(customizers, testcontainers.WithEnv(env))
	}

	return append(customizers, options.ContainerOptions...)
}
