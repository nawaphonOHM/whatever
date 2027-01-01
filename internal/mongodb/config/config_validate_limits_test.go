// This is the text that must appear at the top of source files.

package config

import (
	"testing"
	"time"
)

const (
	// testPortZero is invalid for a standard MongoDB URI.
	testPortZero = 0
	// testPortNegative exercises rejection of a negative port.
	testPortNegative = -1
	// testPortMin is the lowest accepted explicit port.
	testPortMin = 1
	// testPortStandard is the standard MongoDB port.
	testPortStandard = 27017
	// testPortMax is the highest accepted port.
	testPortMax = 65535
	// testPortOverflow is the first port above the accepted range.
	testPortOverflow = 65536
	// testPortLarge exercises rejection of a port well above the limit.
	testPortLarge = 70000
	// testLimitMaxPool is the maximum in the inverted pool bounds case.
	testLimitMaxPool = 10
	// testLimitMinPool exceeds the maximum in the inverted pool bounds case.
	testLimitMinPool = 20
	// errPortRangeMessage is the expected error for invalid port values.
	errPortRangeMessage = "mongodb port must be between 1 and 65535"
)

// TestConfig_Validate_Limits tests port boundary, timeout, and pool limit validation rules.
// An omitted port is valid only for SRV discovery; timeout values may be zero.
// Negative timeouts and invalid pool bounds are rejected independently.
func TestConfig_Validate_Limits(t *testing.T) {
	runValidateCases(t, buildInvalidPortCases())
	runValidateCases(t, buildValidPortCases())
	runValidateCases(t, buildInvalidTimeoutCases())
	runValidateCases(t, buildInvalidPoolCases())
}

// buildInvalidPortCases covers ports outside the permitted range.
func buildInvalidPortCases() []*configValidateCase {
	c0 := validTestConfig()

	c0.Port = testPortZero

	cNeg := validTestConfig()

	cNeg.Port = testPortNegative

	cOver := validTestConfig()

	cOver.Port = testPortOverflow

	cLarge := validTestConfig()

	cLarge.Port = testPortLarge

	return []*configValidateCase{
		{cfg: c0, name: "port zero on standard scheme", expectedErr: errPortRangeMessage},
		{cfg: cNeg, name: "negative port", expectedErr: errPortRangeMessage},
		{cfg: cOver, name: "port overflow 65536", expectedErr: errPortRangeMessage},
		{cfg: cLarge, name: "port 70000", expectedErr: errPortRangeMessage},
	}
}

// buildValidPortCases covers port boundaries and omitted SRV ports.
func buildValidPortCases() []*configValidateCase {
	cMin := validTestConfig()

	cMin.Port = testPortMin

	cMax := validTestConfig()

	cMax.Port = testPortMax

	cStd := validTestConfig()

	cStd.Port = testPortStandard

	cSrvZero := validTestConfig()

	cSrvZero.Protocol = ProtocolMongoDBSrv
	cSrvZero.Port = 0

	return []*configValidateCase{
		{cfg: cMin, name: "valid min boundary port 1", expectedErr: ""},
		{cfg: cMax, name: "valid max boundary port 65535", expectedErr: ""},
		{cfg: cStd, name: "valid standard port 27017", expectedErr: ""},
		{cfg: cSrvZero, name: "valid port 0 on mongodb+srv", expectedErr: ""},
	}
}

// buildInvalidTimeoutCases covers each negative timeout setting.
func buildInvalidTimeoutCases() []*configValidateCase {
	cNegConn := validTestConfig()

	cNegConn.ConnectTimeout = -1 * time.Second

	cNegServer := validTestConfig()

	cNegServer.ServerSelectionTimeout = -1 * time.Second

	cNegSocket := validTestConfig()

	cNegSocket.SocketTimeout = -1 * time.Second

	cNegIdle := validTestConfig()

	cNegIdle.MaxConnIdleTime = -1 * time.Second

	return []*configValidateCase{
		{cfg: cNegConn, name: "negative connect timeout", expectedErr: "mongodb connect timeout cannot be negative"},
		{
			cfg:         cNegServer,
			name:        "negative server selection timeout",
			expectedErr: "mongodb server selection timeout cannot be negative",
		},
		{cfg: cNegSocket, name: "negative socket timeout", expectedErr: "mongodb socket timeout cannot be negative"},
		{
			cfg:         cNegIdle,
			name:        "negative max conn idle time",
			expectedErr: "mongodb max conn idle time cannot be negative",
		},
	}
}

// buildInvalidPoolCases covers zero maximum and inverted pool bounds.
func buildInvalidPoolCases() []*configValidateCase {
	cZeroMaxPool := validTestConfig()

	cZeroMaxPool.MaxPoolSize = 0

	cMinExceedsMax := validTestConfig()

	cMinExceedsMax.MaxPoolSize = testLimitMaxPool
	cMinExceedsMax.MinPoolSize = testLimitMinPool

	return []*configValidateCase{
		{
			cfg:         cZeroMaxPool,
			name:        "max pool size zero",
			expectedErr: "mongodb max pool size must be greater than 0",
		},
		{
			cfg:         cMinExceedsMax,
			name:        "min pool size exceeds max pool size",
			expectedErr: "mongodb min pool size cannot exceed max pool size",
		},
	}
}
