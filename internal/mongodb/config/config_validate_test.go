// This is the text that must appear at the top of source files.

package config

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type (
	// configValidateCase defines a test case for Config.Validate.
	configValidateCase struct {
		cfg         *Config
		name        string
		expectedErr string
	}
)

const (
	// testStandardPort is the port used by the baseline valid configuration.
	testStandardPort = 27017
)

// TestConfig_Validate_RequiredFields tests required field and credentials validation rules on Config struct.
// Anonymous connections are permitted, but partial credentials are rejected.
func TestConfig_Validate_RequiredFields(t *testing.T) {
	emptyHostCfg := validTestConfig()

	emptyHostCfg.Host = ""

	emptyUserCfg := validTestConfig()

	emptyUserCfg.Username = ""

	emptyPassCfg := validTestConfig()

	emptyPassCfg.Password = ""

	unauthenticatedCfg := validTestConfig()

	unauthenticatedCfg.Username = ""
	unauthenticatedCfg.Password = ""

	runValidateCases(t, []*configValidateCase{
		{cfg: nil, name: "nil config", expectedErr: "mongodb config cannot be nil"},
		{cfg: emptyHostCfg, name: "empty Host", expectedErr: "mongodb host cannot be empty"},
		{
			cfg:         emptyUserCfg,
			name:        "empty Username with Password provided",
			expectedErr: "mongodb username cannot be empty when password is provided",
		},
		{
			cfg:         emptyPassCfg,
			name:        "empty Password with Username provided",
			expectedErr: "mongodb password cannot be empty when username is provided",
		},
		{cfg: unauthenticatedCfg, name: "unauthenticated config with both empty", expectedErr: ""},
		{cfg: validTestConfig(), name: "valid authenticated config", expectedErr: ""},
	})
}

// TestConfig_Validate_Protocols tests valid and invalid protocol values.
func TestConfig_Validate_Protocols(t *testing.T) {
	mongodbCfg := validTestConfig()

	mongodbCfg.Protocol = ProtocolMongoDB

	srvCfg := validTestConfig()

	srvCfg.Protocol = ProtocolMongoDBSrv

	invalidProtoCfg := validTestConfig()

	invalidProtoCfg.Protocol = "http"

	emptyProtoCfg := validTestConfig()

	emptyProtoCfg.Protocol = ""

	runValidateCases(t, []*configValidateCase{
		{cfg: mongodbCfg, name: "valid mongodb protocol", expectedErr: ""},
		{cfg: srvCfg, name: "valid mongodb+srv protocol", expectedErr: ""},
		{cfg: invalidProtoCfg, name: "invalid http protocol", expectedErr: "invalid mongodb protocol: http"},
		{cfg: emptyProtoCfg, name: "empty protocol", expectedErr: "invalid mongodb protocol: "},
	})
}

// validTestConfig creates a baseline valid Config instance.
func validTestConfig() *Config {
	cfg := DefaultConfig()

	cfg.Host = "localhost"
	cfg.Port = testStandardPort
	cfg.Username = "testuser"
	cfg.Password = "testpassword"

	return cfg
}

// runSingleValidateCase checks a single validation result in a subtest.
func runSingleValidateCase(t *testing.T, tt *configValidateCase) {
	t.Helper()

	t.Run(tt.name, func(t *testing.T) {
		err := tt.cfg.Validate()
		if tt.expectedErr != "" {
			require.EqualError(t, err, tt.expectedErr)

			return
		}

		assert.NoError(t, err)
	})
}

// runValidateCases runs each non-nil validation case.
func runValidateCases(t *testing.T, cases []*configValidateCase) {
	t.Helper()

	for _, tt := range cases {
		if tt != nil {
			runSingleValidateCase(t, tt)
		}
	}
}
