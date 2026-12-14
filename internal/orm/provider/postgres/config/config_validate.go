package config

import (
	"fmt"
)

const maximumPort = 65535

func (c *Config) Validate() error {
	if c == nil {
		return ErrNilConfig
	}
	return c.validateHostAndSettings()
}

func (c *Config) validateHostAndSettings() error {
	if c.Host == "" {
		return ErrMissingHost
	}
	return c.validateNetworkSettings()
}

func (c *Config) validateNetworkSettings() error {
	if err := c.validatePort(); err != nil {
		return err
	}
	return c.validateSSLAndPool()
}

func (c *Config) validateSSLAndPool() error {
	if err := c.validateSSLMode(); err != nil {
		return err
	}
	return c.validatePoolAndTimeouts()
}

func (c *Config) validatePort() error {
	if c.Port < 1 || c.Port > maximumPort {
		return fmt.Errorf("%w: %d", ErrInvalidPort, c.Port)
	}
	return nil
}

func (c *Config) validateSSLMode() error {
	switch c.SSLMode {
	case "disable", "allow", "prefer", "require", "verify-ca", "verify-full":
		return nil
	default:
		return fmt.Errorf("%w: %s", ErrInvalidSSL, c.SSLMode)
	}
}

func (c *Config) validatePoolAndTimeouts() error {
	if c.MaxConns < 1 {
		return ErrInvalidPool
	}
	if err := c.validateMinConns(); err != nil {
		return err
	}
	return c.validateTimeouts()
}

func (c *Config) validateMinConns() error {
	if c.MinConns < 0 {
		return ErrInvalidPool
	}
	if c.MinConns > c.MaxConns {
		return ErrInvalidPool
	}
	return nil
}

func (c *Config) validateTimeouts() error {
	if c.ConnectTimeout < 0 || c.MaxConnIdleTime < 0 {
		return ErrInvalidTime
	}
	return nil
}
