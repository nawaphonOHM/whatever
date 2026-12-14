package config

import (
	"testing"

	"github.com/stretchr/testify/require"
)

const (
	invalidPortValue = 70000
	invalidMinConns  = 11
	customPortValue  = 5544
)

type validationCase int

const (
	portErrorCase validationCase = iota
	sslErrorCase
	poolErrorCase
)

var validationErrors = [...]error{ErrInvalidPort, ErrInvalidSSL, ErrInvalidPool}

func TestDefaultConfig(t *testing.T) {
	cfg := DefaultConfig()
	require.Equal(t, defaultPort, cfg.Port)
	require.Equal(t, "prefer", cfg.SSLMode)
	require.Equal(t, defaultConnectionTime, cfg.ConnectTimeout)
	require.Equal(t, defaultConnectionIdle, cfg.MaxConnIdleTime)
	require.EqualValues(t, defaultMaximumConns, cfg.MaxConns)
	require.Zero(t, cfg.MinConns)
}

func TestValidateRejectsInvalidSettings(t *testing.T) {
	tests := []struct {
		edit func(*Config)
		name string
		want validationCase
	}{
		{name: "port", edit: func(cfg *Config) { cfg.Port = invalidPortValue }, want: portErrorCase},
		{name: "ssl mode", edit: func(cfg *Config) { cfg.SSLMode = "unknown" }, want: sslErrorCase},
		{name: "pool bounds", edit: func(cfg *Config) { cfg.MinConns = invalidMinConns }, want: poolErrorCase},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			cfg := validConfig()
			test.edit(cfg)
			require.ErrorIs(t, cfg.Validate(), validationErrors[test.want])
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

func validConfig() *Config {
	cfg := DefaultConfig()
	cfg.Host = "localhost"
	return cfg
}
