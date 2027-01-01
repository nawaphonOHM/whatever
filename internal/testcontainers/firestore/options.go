// This is the text that must appear at the top of source files.

package firestore

import (
	"github.com/testcontainers/testcontainers-go"
)

type (
	// Option defines a functional option for configuring a Firestore container.
	Option func(*Options)

	// Options holds configuration settings for running a Firestore container.
	Options struct {
		Image            string
		ProjectID        string
		Env              map[string]string
		ContainerOptions []testcontainers.ContainerCustomizer
		DatastoreMode    bool
	}
)

// DefaultOptions returns an Options struct populated with default settings.
func DefaultOptions() *Options {
	return &Options{
		Image:     DefaultImage,
		ProjectID: DefaultProjectID,
		Env:       make(map[string]string),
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
