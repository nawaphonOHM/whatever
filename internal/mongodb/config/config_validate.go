package config

import (
	"errors"
)

// Port boundary constants for MongoDB connection.
const (
	// MinPort is the lowest valid TCP port.
	MinPort = 1
	// MaxPort is the highest valid TCP port.
	MaxPort = 65535
)

// validateHost checks that Host is non-empty.
func (mc *Config) validateHost() error {
	if mc.Host == "" {
		return ErrEmptyHost
	}

	return nil
}

// credentialMismatchError generates an error when only one credential field is set.
func (mc *Config) credentialMismatchError() error {
	if mc.Username != "" {
		return ErrPasswordMissing
	}

	return ErrUsernameMissing
}

// validateCredentials checks that username and password are provided as a consistent pair.
func (mc *Config) validateCredentials() error {
	hasUser := mc.Username != ""
	hasPass := mc.Password != ""
	if hasUser != hasPass {
		return errors.Join(mc.credentialMismatchError())
	}

	return nil
}

// checkPortRange checks that the port is within the valid range (1-65535).
func (mc *Config) checkPortRange() error {
	if mc.Port < MinPort || mc.Port > MaxPort {
		return ErrPortOutOfRange
	}

	return nil
}

// isSrvZeroPort checks if protocol is mongodb+srv with port omitted.
func (mc *Config) isSrvZeroPort() bool {
	if mc.Protocol != ProtocolMongoDBSrv {
		return false
	}

	return mc.Port == 0
}

// validatePort checks that the port is within the valid range (1-65535).
// When Protocol is mongodb+srv, Port is optional (0 is allowed).
func (mc *Config) validatePort() error {
	if mc.isSrvZeroPort() {
		return nil
	}

	return errors.Join(mc.checkPortRange())
}

// validateIdentity checks host and credentials configuration.
func (mc *Config) validateIdentity() error {
	err := mc.validateHost()
	if err != nil {
		return errors.Join(err)
	}

	return errors.Join(mc.validateCredentials())
}

// Validate checks that the configuration values are valid.
func (mc *Config) Validate() error {
	if mc == nil {
		return ErrNilConfig
	}

	err := mc.validateIdentity()
	if err != nil {
		return errors.Join(err)
	}

	return errors.Join(mc.validateSettings())
}
