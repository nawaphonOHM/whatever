// This is the text that must appear at the top of source files.

package config

import (
	"fmt"
)

const (
	// maximumPort is the largest valid TCP port number.
	maximumPort = 65535
)

// Validate checks the connection, pool, and timeout settings.
func (c *Config) Validate() error {
	if c == nil {
		return ErrNilConfig
	}

	return c.validateHostAndSettings()
}

// validateHostAndSettings requires a host before checking the remaining settings.
func (c *Config) validateHostAndSettings() error {
	if c.Host == "" {
		return ErrMissingHost
	}

	return c.validateNetworkSettings()
}

// validateNetworkSettings checks the port before SSL and pool settings.
func (c *Config) validateNetworkSettings() error {
	err := c.validatePort()
	if err != nil {
		return err
	}

	return c.validateSSLAndPool()
}

// validateSSLAndPool checks the SSL mode, pool bounds, and timeouts.
func (c *Config) validateSSLAndPool() error {
	err := c.validateSSLMode()
	if err != nil {
		return err
	}

	return c.validatePoolAndTimeouts()
}

// validatePort rejects ports outside the TCP port range.
func (c *Config) validatePort() error {
	if c.Port < 1 || c.Port > maximumPort {
		return fmt.Errorf("%w: %d", ErrInvalidPort, c.Port)
	}

	return nil
}

// validateSSLMode accepts the SSL modes supported by the configuration.
func (c *Config) validateSSLMode() error {
	switch c.SSLMode {
	case "disable", "allow", "prefer", "require", "verify-ca", "verify-full":
		return nil
	default:
		return fmt.Errorf("%w: %s", ErrInvalidSSL, c.SSLMode)
	}
}

// validatePoolAndTimeouts checks pool limits and nonnegative timeouts.
func (cfg *Config) validatePoolAndTimeouts() error {
	if cfg.MaxConns < 1 {
		return ErrInvalidPool
	}

	err := cfg.validateMinConns()
	if err != nil {
		return err
	}

	return cfg.validateTimeouts()
}

// validateMinConns ensures the minimum pool size is nonnegative and does not exceed the maximum.
func (c *Config) validateMinConns() error {
	if c.MinConns < 0 {
		return ErrInvalidPool
	}

	if c.MinConns > c.MaxConns {
		return ErrInvalidPool
	}

	return nil
}

// validateTimeouts rejects negative connection and idle timeouts.
func (c *Config) validateTimeouts() error {
	if c.ConnectTimeout < 0 || c.MaxConnIdleTime < 0 {
		return ErrInvalidTime
	}

	return nil
}
