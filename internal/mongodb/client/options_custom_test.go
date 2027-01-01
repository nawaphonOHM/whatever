// This is the text that must appear at the top of source files.

package client

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/nawaphonOHM/whatever/v3/internal/mongodb/config"
)

const (
	testCustomPortVal = 27018
	testCustomUser    = "testuser"
	testCustomPass    = "testpass"
	testCustomHost    = "custom-host"
)

// TestBuildClientOptions_CustomConfig tests options with explicit values.
func TestBuildClientOptions_CustomConfig(t *testing.T) {
	cfg := buildCustomTestConfig()
	clientOpts := BuildClientOptions(cfg)
	require.NotNil(t, clientOpts)

	expectedURI := "mongodb://testuser:testpass@custom-host:27018/?uuidRepresentation=standard&tls=false"
	assert.Equal(t, expectedURI, clientOpts.GetURI())
}

// TestBuildClientOptions_SpecialCharactersAuth tests options with special chars.
func TestBuildClientOptions_SpecialCharactersAuth(t *testing.T) {
	cfg := buildSpecialAuthTestConfig()
	clientOpts := BuildClientOptions(cfg)
	require.NotNil(t, clientOpts)
	require.NotNil(t, clientOpts.Auth)
	assert.Equal(t, "user@name:special", clientOpts.Auth.Username)
	assert.Equal(t, "p@ss/word#123", clientOpts.Auth.Password)
}

// TestBuildClientOptions_PopulatedConfig tests options with populated config.
func TestBuildClientOptions_PopulatedConfig(t *testing.T) {
	cfg := buildPopulatedTestConfig()
	clientOpts := BuildClientOptions(cfg)
	require.NotNil(t, clientOpts)

	expectedURI := "mongodb://admin:secretpassword@custom-host:27018/" +
		"?uuidRepresentation=standard&tls=false&authSource=admin&appName=my-service"
	assert.Equal(t, expectedURI, clientOpts.GetURI())
	verifyCustomClientOptions(t, clientOpts)
}

// buildCustomTestConfig constructs a Config populated with custom parameters.
func buildCustomTestConfig() *config.Config {
	cfg := config.DefaultConfig()

	cfg.Host = testCustomHost
	cfg.Port = testCustomPortVal
	cfg.Username = testCustomUser
	cfg.Password = testCustomPass
	cfg.Protocol = config.ProtocolMongoDB
	cfg.UUIDRepresentation = config.UUIDRepresentationStandard

	return cfg
}

// buildSpecialAuthTestConfig constructs a Config with special auth characters.
func buildSpecialAuthTestConfig() *config.Config {
	cfg := config.DefaultConfig()

	cfg.Host = testCustomHost
	cfg.Port = testCustomPortVal
	cfg.Username = "user@name:special"
	cfg.Password = "p@ss/word#123"
	cfg.Protocol = config.ProtocolMongoDB
	cfg.UUIDRepresentation = config.UUIDRepresentationStandard

	return cfg
}

func buildPopulatedTestConfig() *config.Config {
	return &config.Config{
		Host:                   "custom-host",
		Port:                   testOptionsPort,
		Username:               testOptionsUser,
		Password:               testOptionsPass,
		AuthSource:             testOptionsUser,
		AppName:                testOptionsAppName,
		Protocol:               config.ProtocolMongoDB,
		UUIDRepresentation:     config.UUIDRepresentationStandard,
		ConnectTimeout:         testConnSec * time.Second,
		ServerSelectionTimeout: testSelectSec * time.Second,
		SocketTimeout:          testSocketSec * time.Second,
		MaxConnIdleTime:        testIdleMin * time.Minute,
		MaxPoolSize:            testCustomMaxPool,
		MinPoolSize:            testCustomMinPool,
	}
}

func verifyCustomClientOptions(t *testing.T, clientOpts *options.ClientOptions) {
	t.Helper()
	assert.Equal(t, testOptionsAppName, *clientOpts.AppName)
	assert.Equal(t, testConnSec*time.Second, *clientOpts.ConnectTimeout)
	assert.Equal(t, testSelectSec*time.Second, *clientOpts.ServerSelectionTimeout)
	assert.Equal(t, testSocketSec*time.Second, *clientOpts.Timeout)
	assert.Equal(t, testIdleMin*time.Minute, *clientOpts.MaxConnIdleTime)
	assert.Equal(t, uint64(testCustomMaxPool), *clientOpts.MaxPoolSize)
	assert.Equal(t, uint64(testCustomMinPool), *clientOpts.MinPoolSize)
}
