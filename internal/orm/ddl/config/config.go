package config

import (
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
	intcfg "github.com/nawaphonOHM/whatever/v3/internal/rest/config"
)

func LoadConfig(filenames ...string) (*Config, error) {
	config, err := intcfg.Load[Config](filenames...)
	if err != nil {
		return nil, err
	}
	if err := config.Validate(); err != nil {
		return nil, err
	}
	return config, nil
}

// Validate rejects values that are not supported DDL modes.
func (c *Config) Validate() error {
	_, err := contracts.ParseDDLMode(c.Mode)
	return err
}
