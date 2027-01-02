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
		return fmt.Errorf("%w: %s", ErrInvalidProtocol, mc.Protocol)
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
		return fmt.Errorf("%w: %s", ErrInvalidUUIDRepresentation, mc.UUIDRepresentation)
	}
}

// validateConnectionTimeouts ensures connect and server selection timeouts are non-negative.
func (mc *Config) validateConnectionTimeouts() error {
	if mc.ConnectTimeout < 0 {
		return ErrConnectTimeoutNegative
	}

	if mc.ServerSelectionTimeout < 0 {
		return ErrServerSelectionTimeoutNegative
	}

	return nil
}

// validateOperationTimeouts ensures socket and idle timeouts are non-negative.
func (mc *Config) validateOperationTimeouts() error {
	if mc.SocketTimeout < 0 {
		return ErrSocketTimeoutNegative
	}

	if mc.MaxConnIdleTime < 0 {
		return ErrMaxConnIdleTimeNegative
	}

	return nil
}

// validateTimeouts ensures all configured timeout durations are non-negative.
func (mc *Config) validateTimeouts() error {
	err := mc.validateConnectionTimeouts()
	if err != nil {
		return errors.Join(err)
	}

	err = mc.validateOperationTimeouts()
	if err != nil {
		return errors.Join(err)
	}

	return nil
}

// validatePool ensures connection pool capacity bounds are valid.
func (mc *Config) validatePool() error {
	if mc.MaxPoolSize == 0 {
		return ErrMaxPoolSizeZero
	}

	if mc.MinPoolSize > mc.MaxPoolSize {
		return ErrMinPoolSizeExceedsMax
	}

	return nil
}

// validateNetworkSettings verifies port, protocol, and UUID representation settings.
func (mc *Config) validateNetworkSettings() error {
	err := mc.validatePort()
	if err != nil {
		return errors.Join(err)
	}

	err = mc.validateProtocol()
	if err != nil {
		return errors.Join(err)
	}

	return errors.Join(mc.validateUUIDRepresentation())
}

// validateLifecycleSettings verifies timeout and pool limits.
func (mc *Config) validateLifecycleSettings() error {
	err := mc.validateTimeouts()
	if err != nil {
		return errors.Join(err)
	}

	err = mc.validatePool()
	if err != nil {
		return errors.Join(err)
	}

	return nil
}

// validateSettings verifies port, protocol, UUID representation, timeout, and pool settings.
func (mc *Config) validateSettings() error {
	err := mc.validateNetworkSettings()
	if err != nil {
		return errors.Join(err)
	}

	err = mc.validateLifecycleSettings()
	if err != nil {
		return errors.Join(err)
	}

	return nil
}
