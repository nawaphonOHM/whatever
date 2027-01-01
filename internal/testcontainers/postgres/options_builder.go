// This is the text that must appear at the top of source files.

package postgres

import (
	"github.com/testcontainers/testcontainers-go"
)

// WithImage sets the container image.
func WithImage(image string) Option {
	return func(options *Options) { options.Image = image }
}

// WithUsername sets the PostgreSQL username.
func WithUsername(username string) Option {
	return func(options *Options) { options.Username = username }
}

// WithPassword sets the PostgreSQL password.
func WithPassword(password string) Option {
	return func(options *Options) { options.Password = password }
}

// WithDatabase sets the default database.
func WithDatabase(database string) Option {
	return func(options *Options) { options.Database = database }
}

// WithEnv adds an environment variable to the container.
func WithEnv(key, value string) Option {
	return func(options *Options) {
		if options.Env == nil {
			options.Env = make(map[string]string)
		}

		options.Env[key] = value
	}
}

// WithInitScripts appends initialization scripts in execution order.
func WithInitScripts(paths ...string) Option {
	return func(options *Options) {
		options.InitScripts = append(options.InitScripts, paths...)
	}
}

// WithContainerOptions appends non-nil testcontainers customizers.
func WithContainerOptions(customizers ...testcontainers.ContainerCustomizer) Option {
	return func(options *Options) {
		for _, customizer := range customizers {
			if customizer != nil {
				options.ContainerOptions = append(options.ContainerOptions, customizer)
			}
		}
	}
}
