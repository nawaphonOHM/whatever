package config

import (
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

func (c *Config) Validate() error {
	_, err := ParseSize(c.ReadBatchSize)
	return err
}

func (c *Config) Bytes() (int64, error) {
	return ParseSize(c.ReadBatchSize)
}
