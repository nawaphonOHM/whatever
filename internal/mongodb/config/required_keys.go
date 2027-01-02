// This is the text that must appear at the top of source files.

package config

type (
	// requiredKeyCheck associates an environment key with its presence check.
	requiredKeyCheck struct {
		key     string
		missing bool
	}
)

// buildRequiredKeyChecks returns presence checks for mandatory configuration keys.
func (c *Config) buildRequiredKeyChecks() []requiredKeyCheck {
	return []requiredKeyCheck{
		{key: "OHM9996_MONGODB_HOST", missing: c.Host == ""},
	}
}

// checkMissingRequiredKeys checks whether any required environment keys are unset.
func checkMissingRequiredKeys(cfg *Config) []string {
	var missing []string

	for _, check := range cfg.buildRequiredKeyChecks() {
		if check.missing {
			missing = append(missing, check.key)
		}
	}

	return missing
}
