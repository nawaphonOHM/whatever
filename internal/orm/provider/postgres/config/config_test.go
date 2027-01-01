// This is the text that must appear at the top of source files.

package config

import (
	"testing"

	"github.com/stretchr/testify/require"
)

const (
	// invalidPortValue exceeds the valid TCP port range.
	invalidPortValue = 70000
	// invalidMinConns exceeds the default maximum pool size.
	invalidMinConns = 11
	// customPortValue is the port supplied through the test environment.
	customPortValue = 5544
)

func TestDefaultConfig(t *testing.T) {
	cfg := DefaultConfig()
	require.Equal(t, defaultPort, cfg.Port)
	require.Equal(t, "prefer", cfg.SSLMode)
	require.Equal(t, defaultConnectionTime, cfg.ConnectTimeout)
	require.Equal(t, defaultConnectionIdle, cfg.MaxConnIdleTime)
	require.Equal(t, int32(defaultMaximumConns), cfg.MaxConns)
	require.Zero(t, cfg.MinConns)
}

func TestValidateRejectsInvalidSettings(t *testing.T) {
	tests := []struct {
		edit func(*Config)
		want error
		name string
	}{
		{name: "port", edit: func(cfg *Config) { cfg.Port = invalidPortValue }, want: ErrInvalidPort},
		{name: "ssl mode", edit: func(cfg *Config) { cfg.SSLMode = "unknown" }, want: ErrInvalidSSL},
		{name: "pool bounds", edit: func(cfg *Config) { cfg.MinConns = invalidMinConns }, want: ErrInvalidPool},
	}
	for index := range tests {
		test := &tests[index]
		t.Run(test.name, func(t *testing.T) {
			cfg := validConfig()
			test.edit(cfg)
			require.ErrorIs(t, cfg.Validate(), test.want)
		})
	}
}

func TestLoadConfigUsesEnvironment(t *testing.T) {
	t.Setenv("OHM9996_POSTGRES_HOST", "localhost")
	t.Setenv("OHM9996_POSTGRES_PORT", "5544")

	cfg, err := LoadConfig()
	require.NoError(t, err)
	require.Equal(t, "localhost", cfg.Host)
	require.Equal(t, customPortValue, cfg.Port)
}

func TestLoadConfigGracefullyRejectsMissingHost(t *testing.T) {
	t.Setenv("OHM9996_POSTGRES_HOST", "")

	previous := SetExitFunc(func(int) {})

	defer func() { SetExitFunc(previous) }()

	_, err := LoadConfig()
	require.ErrorIs(t, err, ErrMissingHost)
}

// validConfig adds the required host to the default settings.
func validConfig() *Config {
	cfg := DefaultConfig()

	cfg.Host = "localhost"

	return cfg
}
