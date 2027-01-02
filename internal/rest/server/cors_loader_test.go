package server

import (
	"encoding/json"
	"testing"

	intcfg "github.com/nawaphonOHM/whatever/v3/internal/rest/config"
	"github.com/nawaphonOHM/whatever/v3/internal/rest/middleware"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	testCORSYAMLEnv             = "OHM9996_SERVER_CORS_YML_YAML"
	testCORSJSONEnv             = "OHM9996_SERVER_CORS_JSON"
	testCORSSentinel            = "https://private-cors-config.example.com"
	testYAMLConfig              = "allow-origins:\n  - https://yaml.example.com\n"
	testJSONConfig              = `{"allow-origins":["https://json.example.com"]}`
	testInvalidJSONOriginPrefix = `{"allow-origins":["`
	testInvalidJSONSchemaSuffix = `"],"unknown-property":true}`
)

func TestLoadCORSConfig_EnvironmentFormats(t *testing.T) {
	tests := []struct {
		name string
		cfg  HTTPFields
	}{
		{
			name: "yaml",
			cfg:  HTTPFields{CORSYAML: testYAMLConfig},
		},
		{
			name: "json",
			cfg:  HTTPFields{CORSJSON: testJSONConfig},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			corsCfg := loadCORSConfig(configWithHTTPFields(tc.cfg))
			assert.Equal(t, []string{"https://" + tc.name + ".example.com"}, corsCfg.AllowOrigins)
		})
	}
}

func TestCORSFileConfig_JSONUsesSchemaPropertyNames(t *testing.T) {
	config := CORSFileConfig{
		AllowMethods:   []string{"GET"},
		RequestMethods: []string{"POST"},
		AllowOrigins:   []string{"https://cors.example.com"},
		AllowHeaders:   []string{"Content-Type"},
		RequestHeaders: []string{"Authorization"},
	}

	encoded, err := json.Marshal(config)
	require.NoError(t, err)
	assert.JSONEq(
		t,
		`{"allow-methods":["GET"],"request-methods":["POST"],"allow-origins":["https://cors.example.com"],"allow-headers":["Content-Type"],"request-headers":["Authorization"]}`,
		string(encoded),
	)

	var decoded CORSFileConfig
	require.NoError(t, json.Unmarshal(encoded, &decoded))
	assert.Equal(t, config, decoded)
}

func TestLoadCORSConfig_JSONTakesPrecedence(t *testing.T) {
	cfg := configWithHTTPFields(HTTPFields{
		CORSYAML: testYAMLConfig,
		CORSJSON: testJSONConfig,
	})

	corsCfg := loadCORSConfig(cfg)
	assert.Equal(t, []string{"https://json.example.com"}, corsCfg.AllowOrigins)
}

func TestLoadCORSConfig_AbsentValuesLogInfoAndDisable(t *testing.T) {
	tests := []struct {
		cfg  *Config
		name string
	}{
		{name: "nil config"},
		{name: "empty config", cfg: &Config{}},
		{name: "whitespace values", cfg: configWithHTTPFields(HTTPFields{
			CORSYAML: " \t\n ",
			CORSJSON: " \t\n ",
		})},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			buf, reset := setupLifecycleLogger(t)
			defer reset()

			assert.Equal(t, middleware.DefaultCORSConfig(), loadCORSConfig(tc.cfg))
			entry := findLogEntry(parseJSONLogs(t, buf.Bytes()), msgCORSNotConfigured)
			require.NotNil(t, entry)
			assert.Equal(t, "INFO", entry[levelField])
		})
	}
}

func TestConfig_LoadsCORSEnvironmentValues(t *testing.T) {
	clearServerConfigEnv(t)
	t.Setenv(testCORSYAMLEnv, testYAMLConfig)
	t.Setenv(testCORSJSONEnv, testJSONConfig)

	cfg, err := intcfg.Load[Config]()
	require.NoError(t, err)
	assert.YAMLEq(t, testYAMLConfig, cfg.CORSYAML)
	assert.Equal(t, testJSONConfig, cfg.CORSJSON)
}
