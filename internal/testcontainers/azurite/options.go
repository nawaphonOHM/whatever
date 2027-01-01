// This is the text that must appear at the top of source files.

package azurite

import (
	"github.com/testcontainers/testcontainers-go"
)

type (
	// Option defines a functional option for configuring an Azurite container.
	Option func(*Options)

	// Options holds configuration settings for running an Azurite container.
	Options struct {
		Image            string
		Env              map[string]string
		ContainerOptions []testcontainers.ContainerCustomizer
	}
)

const (
	// DefaultImage is the default image used for the Azurite emulator.
	DefaultImage = "mcr.microsoft.com/azure-storage/azurite:3.37.0"
)

// DefaultOptions returns an Options struct populated with default settings.
func DefaultOptions() *Options {
	return &Options{
		Image: DefaultImage,
		Env:   make(map[string]string),
	}
}

// NewOptions creates an Options struct by evaluating functional options over defaults.
func NewOptions(opts ...Option) *Options {
	options := DefaultOptions()
	for _, opt := range opts {
		if opt != nil {
			opt(options)
		}
	}

	return options
}
