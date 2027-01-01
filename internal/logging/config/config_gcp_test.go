/*
This is the text that must appear at the top of source files.
*/

package config_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/nawaphonOHM/whatever/v3/internal/logging/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestConfig_IsGCP(t *testing.T) {
	runIsGCPTableTests(t)
}

func TestLoad_CloudProviderEnv(t *testing.T) {
	clearEnv(t)
	t.Setenv(testEnvCloudProvider, testValGCP)

	cfg, err := config.Load()
	require.NoError(t, err)
	require.NotNil(t, cfg)
	assert.Equal(t, testValGCP, cfg.CloudProvider)
	assert.True(t, cfg.IsGCP())
}

func TestLoad_DotEnvFile_CloudProvider(t *testing.T) {
	clearEnv(t)

	envPath := filepath.Join(t.TempDir(), ".env.gcp")
	content := []byte("OHM9996_CLOUD_PROVIDER=gcp\n" +
		"OHM9996_LOGGING_OUTPUT=stdout\n" +
		"OHM9996_LOGGING_LEVEL=info\n" +
		"OHM9996_LOGGING_FORMAT=json\n")
	require.NoError(t, os.WriteFile(envPath, content, testDotEnvPerm))

	cfg, err := config.Load(envPath)
	require.NoError(t, err)
	require.NotNil(t, cfg)
	assert.Equal(t, testValGCP, cfg.CloudProvider)
	assert.True(t, cfg.IsGCP())
}

// runIsGCPTableTests checks cloud-provider normalization.
func runIsGCPTableTests(t *testing.T) {
	t.Helper()

	tests := []struct {
		cfg      *config.Config
		name     string
		expected bool
	}{
		{name: "nil", cfg: nil, expected: false},
		{name: "empty", cfg: &config.Config{CloudProvider: ""}, expected: false},
		{name: "lowercase", cfg: &config.Config{CloudProvider: testValGCP}, expected: true},
		{name: "uppercase", cfg: &config.Config{CloudProvider: "GCP"}, expected: true},
		{name: "mixed", cfg: &config.Config{CloudProvider: "Gcp"}, expected: true},
		{name: "whitespace", cfg: &config.Config{CloudProvider: "  gcp \t\n"}, expected: true},
		{name: "aws", cfg: &config.Config{CloudProvider: testValAWS}, expected: false},
		{name: "azure", cfg: &config.Config{CloudProvider: "azure"}, expected: false},
		{name: "spaces", cfg: &config.Config{CloudProvider: "   "}, expected: false},
	}
	for i := range tests {
		tt := tests[i]
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, tt.cfg.IsGCP())
		})
	}
}
