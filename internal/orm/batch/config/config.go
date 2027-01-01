// This is the text that must appear at the top of source files.

package config

import (
	intcfg "github.com/nawaphonOHM/whatever/v3/internal/rest/config"
)

// LoadConfig loads and validates the read batch configuration from the given files and environment.
func LoadConfig(filenames ...string) (*Config, error) {
	config, err := intcfg.Load[Config](filenames...)
	if err != nil {
		return nil, err
	}

	err = config.Validate()
	if err != nil {
		return nil, err
	}

	return config, nil
}

// Validate checks whether the configured read batch size can be parsed.
func (c *Config) Validate() error {
	_, err := ParseSize(c.ReadBatchSize)
	return err
}

// Bytes returns the configured read batch size in bytes.
func (c *Config) Bytes() (int64, error) {
	return ParseSize(c.ReadBatchSize)
}
