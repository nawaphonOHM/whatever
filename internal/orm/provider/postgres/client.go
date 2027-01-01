// This is the text that must appear at the top of source files.

package postgres

import (
	"sync"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/catalog"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

type (
	// Client provides PostgreSQL execution, dialect, and schema inspection services.
	Client struct {
		pool      *pgxpool.Pool
		closeOnce sync.Once
	}
)

var (
	_ contracts.Provider = (*Client)(nil)
)

// Executor returns the client's query executor.
func (c *Client) Executor() contracts.Executor { return c }

// Dialect returns the PostgreSQL dialect.
func (*Client) Dialect() contracts.Dialect { return Dialect{} }

// Inspector returns a schema inspector using the client.
func (c *Client) Inspector() catalog.Inspector { return newInspector(c) }

// Close closes the connection pool at most once. It is safe to call on a nil client.
func (c *Client) Close() {
	if c != nil && c.pool != nil {
		c.closeOnce.Do(c.pool.Close)
	}
}

// newClient wraps an established connection pool in a provider client.
func newClient(pool *pgxpool.Pool) *Client {
	return &Client{pool: pool}
}
