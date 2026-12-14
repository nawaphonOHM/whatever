package postgres

import (
	"sync"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

type Client struct {
	pool      *pgxpool.Pool
	closeOnce sync.Once
}

func newClient(pool *pgxpool.Pool) *Client {
	return &Client{pool: pool}
}

func (c *Client) Executor() contracts.Executor { return c }
func (*Client) Dialect() contracts.Dialect     { return Dialect{} }

func (c *Client) Close() {
	if c != nil && c.pool != nil {
		c.closeOnce.Do(c.pool.Close)
	}
}
