// This is the text that must appear at the top of source files.

package postgres

import (
	"github.com/testcontainers/testcontainers-go"
)

type (
	// Option configures a PostgreSQL container.
	Option func(*Options)

	// Options holds the settings used to start a PostgreSQL container.
	Options struct {
		Image            string
		Username         string
		Password         string
		Database         string
		Env              map[string]string
		InitScripts      []string
		ContainerOptions []testcontainers.ContainerCustomizer
	}
)

// DefaultOptions returns the default container settings.
func DefaultOptions() *Options {
	return &Options{Image: DefaultImage, Username: "postgres", Password: "postgres",
		Database: "postgres", Env: make(map[string]string)}
}

// NewOptions applies opts to the default settings, ignoring nil options.
func NewOptions(opts ...Option) *Options {
	options := DefaultOptions()
	for _, option := range opts {
		if option != nil {
			option(options)
		}
	}

	return options
}
