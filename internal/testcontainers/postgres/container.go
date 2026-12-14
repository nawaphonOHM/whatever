package postgres

import tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"

type Container struct {
	rawContainer    *tcpostgres.PostgresContainer
	defaultDatabase string
	username        string
	password        string
}

func NewContainer(raw *tcpostgres.PostgresContainer, options *Options) *Container {
	resolved := options
	if resolved == nil {
		resolved = DefaultOptions()
	}
	return &Container{rawContainer: raw, defaultDatabase: resolved.Database,
		username: resolved.Username, password: resolved.Password}
}

func (c *Container) checkRunning() error {
	if c == nil {
		return ErrNilContainer
	}
	if c.rawContainer == nil {
		return ErrContainerNotRunning
	}
	return nil
}

func (c *Container) Database() string {
	if c == nil {
		return ""
	}
	return c.defaultDatabase
}

func (c *Container) Username() string {
	if c == nil {
		return ""
	}
	return c.username
}

func (c *Container) Password() string {
	if c == nil {
		return ""
	}
	return c.password
}

func (c *Container) RawContainer() *tcpostgres.PostgresContainer {
	if c == nil {
		return nil
	}
	return c.rawContainer
}
