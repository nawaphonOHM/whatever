package server

import (
	"fmt"
	"time"

	"github.com/caarlos0/env/v11"
	otelcfg "github.com/nawaphonOHM/whatever/v3/internal/opentelemetry/config"
)

// serverEnvironment groups server fields under their existing environment prefix.
type serverEnvironment struct {
	// These slices retain the configured proxy lists.
	TrustedProxies         []string      `env:"TRUSTED_PROXIES"`
	RemoteIPHeaders        []string      `env:"REMOTE_IP_HEADERS"`
	CORSPath               string        `env:"CORS_PATH"`
	// These aliases preserve the CORS file variable names with acronym-safe tags.
	CorsYmlYaml            string        `env:"CORS_YML_YAML"`
	CorsJson               string        `env:"CORS_JSON"`
	Host                   string        `env:"HOST"`
	DisplayName            string        `env:"DISPLAY_NAME"`
	ProfilePath            string        `env:"PROFILE_PATH"`
	// Duration and size fields retain their original environment value types.
	ReadTimeout            dur           `env:"READ_TIMEOUT"`
	WriteTimeout           dur           `env:"WRITE_TIMEOUT"`
	IdleTimeout            dur           `env:"IDLE_TIMEOUT"`
	ShutdownTimeout        dur           `env:"SHUTDOWN_TIMEOUT"`
	MaxBodySize            int64         `env:"MAX_BODY_SIZE"`
	ReadHeaderTimeout      time.Duration `env:"READ_HEADER_TIMEOUT"`
	MaxHeaderBytes         int           `env:"MAX_HEADER_BYTES"`
	Port                   int           `env:"PORT"`
	// Boolean fields retain the server's feature-toggle defaults.
	ForwardedByClientIP    bool          `env:"FORWARDED_BY_CLIENT_IP"`
	RedirectTrailingSlash  bool          `env:"REDIRECT_TRAILING_SLASH"`
	RedirectFixedPath      bool          `env:"REDIRECT_FIXED_PATH"`
	HandleMethodNotAllowed bool          `env:"HANDLE_METHOD_NOT_ALLOWED"`
	UseRawPath             bool          `env:"USE_RAW_PATH"`
	UnescapePathValues     bool          `env:"UNESCAPE_PATH_VALUES"`
	RemoveExtraSlash       bool          `env:"REMOVE_EXTRA_SLASH"`
	EnableAccessLog        bool          `env:"ENABLE_ACCESS_LOG"`
	EnableMetrics          bool          `env:"ENABLE_METRICS"`
	EnableProfiling        bool          `env:"ENABLE_PROFILING"`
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
	// Server has the original server-specific prefix.
	Server serverEnvironment `envPrefix:"OHM9996_SERVER_"`
	// Gin mode uses a separate group prefix.
	Gin    ginEnvironment    `envPrefix:"OHM9996_GIN_"`
	// Application version is stored under the shared OHM9996_ root.
	App    appEnvironment    `envPrefix:"OHM9996_APP_"`
	// OTel retains explicit variable tags from its own config type.
	OTel   otelcfg.Config
}

// ParseEnv parses environment values while preserving the public Config shape.
func (c *Config) ParseEnv() error {
	// Start from defaults so absent variables retain their configured values.
	parsed := configEnvironment{
		// Server values are copied so absent variables retain their defaults.
		Server: serverEnvironment{
			TrustedProxies:         c.TrustedProxies,
			RemoteIPHeaders:        c.RemoteIPHeaders,
			CORSPath:               c.CORSPath,
			CorsYmlYaml:            c.CORSYAML,
			CorsJson:               c.CORSJSON,
			Host:                   c.Host,
			DisplayName:            c.DisplayName,
			ProfilePath:            c.ProfilePath,
			ReadTimeout:            c.ReadTimeout,
			WriteTimeout:           c.WriteTimeout,
			IdleTimeout:            c.IdleTimeout,
			ShutdownTimeout:        c.ShutdownTimeout,
			MaxBodySize:            c.MaxBodySize,
			ReadHeaderTimeout:      c.ReadHeaderTimeout,
			MaxHeaderBytes:         c.MaxHeaderBytes,
			Port:                   c.Port,
			ForwardedByClientIP:    c.ForwardedByClientIP,
			RedirectTrailingSlash:  c.RedirectTrailingSlash,
			RedirectFixedPath:      c.RedirectFixedPath,
			HandleMethodNotAllowed: c.HandleMethodNotAllowed,
			UseRawPath:             c.UseRawPath,
			UnescapePathValues:     c.UnescapePathValues,
			RemoveExtraSlash:       c.RemoveExtraSlash,
			EnableAccessLog:        c.EnableAccessLog,
			EnableMetrics:          c.EnableMetrics,
			EnableProfiling:        c.EnableProfiling,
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
		return fmt.Errorf("parse REST server environment: %w", err)
	}
	// Copy parsed groups back only after all conversions have succeeded.
	// This keeps the original Config API while isolating environment naming.
	c.HTTPFields = HTTPFields{
		CORSPath:               parsed.Server.CORSPath,
		CORSYAML:               parsed.Server.CorsYmlYaml,
		CORSJSON:               parsed.Server.CorsJson,
		RedirectTrailingSlash:  parsed.Server.RedirectTrailingSlash,
		RedirectFixedPath:      parsed.Server.RedirectFixedPath,
		HandleMethodNotAllowed: parsed.Server.HandleMethodNotAllowed,
		UseRawPath:             parsed.Server.UseRawPath,
		UnescapePathValues:     parsed.Server.UnescapePathValues,
		RemoveExtraSlash:       parsed.Server.RemoveExtraSlash,
	}
	c.ProxyFields = ProxyFields{
		TrustedProxies:      parsed.Server.TrustedProxies,
		RemoteIPHeaders:     parsed.Server.RemoteIPHeaders,
		ForwardedByClientIP: parsed.Server.ForwardedByClientIP,
	}
	c.ResourceFields = ResourceFields{
		MaxBodySize:       parsed.Server.MaxBodySize,
		ReadHeaderTimeout: parsed.Server.ReadHeaderTimeout,
		MaxHeaderBytes:    parsed.Server.MaxHeaderBytes,
	}
	c.TimeoutFields = TimeoutFields{
		ReadTimeout:     parsed.Server.ReadTimeout,
		WriteTimeout:    parsed.Server.WriteTimeout,
		IdleTimeout:     parsed.Server.IdleTimeout,
		ShutdownTimeout: parsed.Server.ShutdownTimeout,
	}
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