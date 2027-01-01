// This is the text that must appear at the top of source files.

package postgres

import (
	"fmt"
	"net"
	"net/url"
	"strconv"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/provider/postgres/config"
)

// buildPoolConfig translates connection and pool settings into a pgx configuration.
func buildPoolConfig(cfg *config.Config) (*pgxpool.Config, error) {
	parsed, err := pgxpool.ParseConfig(connectionURL(cfg))
	if err != nil {
		return nil, fmt.Errorf("failed to parse postgres connection config: %w", err)
	}

	parsed.MaxConnIdleTime = cfg.MaxConnIdleTime
	parsed.MaxConns = cfg.MaxConns
	parsed.MinConns = cfg.MinConns
	parsed.ConnConfig.ConnectTimeout = cfg.ConnectTimeout

	if cfg.AppName != "" {
		parsed.ConnConfig.RuntimeParams["application_name"] = cfg.AppName
	}

	return parsed, nil
}

// connectionURL encodes the endpoint, credentials, database, and SSL mode as a PostgreSQL URL.
func connectionURL(cfg *config.Config) string {
	endpoint := net.JoinHostPort(cfg.Host, strconv.Itoa(cfg.Port))
	urlValue := &url.URL{Scheme: "postgres", Host: endpoint, Path: "/" + cfg.Database}
	if cfg.Username != "" {
		urlValue.User = url.UserPassword(cfg.Username, cfg.Password)
	}

	query := url.Values{"sslmode": []string{cfg.SSLMode}}

	urlValue.RawQuery = query.Encode()

	return urlValue.String()
}
