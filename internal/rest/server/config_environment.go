package server

import (
	"github.com/caarlos0/env/v11"
	otelcfg "github.com/nawaphonOHM/whatever/v3/internal/opentelemetry/config"
)

// serverEnvironment groups server fields under their existing environment prefix.
type serverEnvironment struct {
	// The embedded option groups share the OHM9996_SERVER_ prefix.
	HTTPFields
	ProxyFields
	ResourceFields
	TimeoutFields
	// These fields retain their existing server variable suffixes.
	Host            string `env:"HOST"`
	DisplayName     string `env:"DISPLAY_NAME"`
	ProfilePath     string `env:"PROFILE_PATH"`
	CorsYmlYaml     string `env:"CORS_YML_YAML"`
	Port            int    `env:"PORT"`
	EnableAccessLog bool   `env:"ENABLE_ACCESS_LOG"`
	EnableMetrics   bool   `env:"ENABLE_METRICS"`
	EnableProfiling bool   `env:"ENABLE_PROFILING"`
}

// ginEnvironment maps Gin's mode variable without changing its external name.
type ginEnvironment struct {
	Mode string `env:"MODE"`
}

// appEnvironment maps the application version variable.
type appEnvironment struct {
	Version string `env:"VERSION"`
}

// configEnvironment holds the logical prefixes for each existing config group.
type configEnvironment struct {
	Server serverEnvironment `envPrefix:"OHM9996_SERVER_"`
	Gin    ginEnvironment    `envPrefix:"OHM9996_GIN_"`
	App    appEnvironment    `envPrefix:"OHM9996_APP_"`
	OTel   otelcfg.Config
}

// ParseEnv parses environment values while preserving the public Config shape.
func (c *Config) ParseEnv() error {
	// Start from defaults so absent variables retain their configured values.
	parsed := configEnvironment{
		Server: serverEnvironment{
			HTTPFields:      c.HTTPFields,
			ProxyFields:     c.ProxyFields,
			ResourceFields:  c.ResourceFields,
			TimeoutFields:   c.TimeoutFields,
			Host:            c.Host,
			DisplayName:     c.DisplayName,
			ProfilePath:     c.ProfilePath,
			CorsYmlYaml:     c.CORSYAML,
			Port:            c.Port,
			EnableAccessLog: c.EnableAccessLog,
			EnableMetrics:   c.EnableMetrics,
			EnableProfiling: c.EnableProfiling,
		},
		// Gin and application fields retain their independent prefixes.
		Gin: ginEnvironment{Mode: c.Mode},
		App: appEnvironment{Version: c.AppVersion},
	}
	// OTel fields keep their explicit names while the other groups use envPrefix.
	if c.OTel != nil {
		parsed.OTel = *c.OTel
	} else {
		parsed.OTel = *otelcfg.DefaultConfig()
	}
	if err := env.Parse(&parsed); err != nil {
		return err
	}
	// Assign only after every environment value has parsed successfully.
	// Keep the legacy CORS YAML field connected to its established env key.
	parsed.Server.HTTPFields.CORSYAML = parsed.Server.CorsYmlYaml
	// Copy parsed groups back only after all conversions have succeeded.
	c.HTTPFields = parsed.Server.HTTPFields
	c.ProxyFields = parsed.Server.ProxyFields
	c.ResourceFields = parsed.Server.ResourceFields
	c.TimeoutFields = parsed.Server.TimeoutFields
	c.Host = parsed.Server.Host
	c.Port = parsed.Server.Port
	c.DisplayName = parsed.Server.DisplayName
	c.ProfilePath = parsed.Server.ProfilePath
	c.EnableAccessLog = parsed.Server.EnableAccessLog
	c.EnableMetrics = parsed.Server.EnableMetrics
	c.EnableProfiling = parsed.Server.EnableProfiling
	c.Mode = parsed.Gin.Mode
	c.AppVersion = parsed.App.Version
	c.OTel = &parsed.OTel
	return nil
}