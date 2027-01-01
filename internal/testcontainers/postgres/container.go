// This is the text that must appear at the top of source files.

package postgres

import (
	tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"
)

type (
	// Container wraps a PostgreSQL testcontainer and its connection settings.
	Container struct {
		rawContainer    *tcpostgres.PostgresContainer
		defaultDatabase string
		username        string
		password        string
	}
)

// NewContainer wraps raw using the supplied options, or defaults if options is nil.
func NewContainer(raw *tcpostgres.PostgresContainer, options *Options) *Container {
	resolved := options
	if resolved == nil {
		resolved = DefaultOptions()
	}

	return &Container{rawContainer: raw, defaultDatabase: resolved.Database,
		username: resolved.Username, password: resolved.Password}
}

// checkRunning checks the receiver and its underlying container.
func (c *Container) checkRunning() error {
	if c == nil {
		return ErrNilContainer
	}

	if c.rawContainer == nil {
		return ErrContainerNotRunning
	}

	return nil
}

// Database returns the configured default database.
func (c *Container) Database() string {
	if c == nil {
		return ""
	}

	return c.defaultDatabase
}

// Username returns the configured username.
func (c *Container) Username() string {
	if c == nil {
		return ""
	}

	return c.username
}

// Password returns the configured password.
func (c *Container) Password() string {
	if c == nil {
		return ""
	}

	return c.password
}

// RawContainer returns the underlying testcontainer.
func (c *Container) RawContainer() *tcpostgres.PostgresContainer {
	if c == nil {
		return nil
	}

	return c.rawContainer
}
