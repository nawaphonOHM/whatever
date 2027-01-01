// This is the text that must appear at the top of source files.

package config

import (
	"errors"
	"fmt"
)

// validateProtocol verifies that the protocol is either mongodb or mongodb+srv.
func (mc *Config) validateProtocol() error {
	switch mc.Protocol {
	case ProtocolMongoDB, ProtocolMongoDBSrv:
		return nil
	default:
		return fmt.Errorf("invalid mongodb protocol: %s", mc.Protocol)
	}
}

// validateUUIDRepresentation checks that the UUID representation is a supported format.
func (mc *Config) validateUUIDRepresentation() error {
	switch mc.UUIDRepresentation {
	case UUIDRepresentationUnspecified,
		UUIDRepresentationStandard,
		UUIDRepresentationCSharpLegacy,
		UUIDRepresentationJavaLegacy,
		UUIDRepresentationPythonLegacy:
		return nil
	default:
		return fmt.Errorf("invalid mongodb uuid representation: %s", mc.UUIDRepresentation)
	}
}

// validateConnectionTimeouts ensures connect and server selection timeouts are non-negative.
func (mc *Config) validateConnectionTimeouts() error {
	if mc.ConnectTimeout < 0 {
		return errors.New("mongodb connect timeout cannot be negative")
	}

	if mc.ServerSelectionTimeout < 0 {
		return errors.New("mongodb server selection timeout cannot be negative")
	}

	return nil
}

// validateOperationTimeouts ensures socket and idle timeouts are non-negative.
func (mc *Config) validateOperationTimeouts() error {
	if mc.SocketTimeout < 0 {
		return errors.New("mongodb socket timeout cannot be negative")
	}

	if mc.MaxConnIdleTime < 0 {
		return errors.New("mongodb max conn idle time cannot be negative")
	}

	return nil
}

// validateTimeouts ensures all configured timeout durations are non-negative.
func (mc *Config) validateTimeouts() error {
	err := mc.validateConnectionTimeouts()
	if err != nil {
		return err
	}

	return mc.validateOperationTimeouts()
}

// validatePool ensures connection pool capacity bounds are valid.
func (mc *Config) validatePool() error {
	if mc.MaxPoolSize == 0 {
		return errors.New("mongodb max pool size must be greater than 0")
	}

	if mc.MinPoolSize > mc.MaxPoolSize {
		return errors.New("mongodb min pool size cannot exceed max pool size")
	}

	return nil
}

// validateNetworkSettings verifies port, protocol, and UUID representation settings.
func (mc *Config) validateNetworkSettings() error {
	err := mc.validatePort()
	if err != nil {
		return err
	}

	err = mc.validateProtocol()
	if err != nil {
		return err
	}

	return mc.validateUUIDRepresentation()
}

// validateLifecycleSettings verifies timeout and pool limits.
func (mc *Config) validateLifecycleSettings() error {
	err := mc.validateTimeouts()
	if err != nil {
		return err
	}

	return mc.validatePool()
}

// validateSettings verifies port, protocol, UUID representation, timeout, and pool settings.
func (mc *Config) validateSettings() error {
	err := mc.validateNetworkSettings()
	if err != nil {
		return err
	}

	return mc.validateLifecycleSettings()
}
