// Package sqlbuilder re-exports the go-sqlbuilder types used by pkg/orm.
package sqlbuilder

import hsb "github.com/huandu/go-sqlbuilder"

// Flavor controls the format of compiled SQL.
type Flavor = hsb.Flavor

// Cond represents a SQL condition.
type Cond = hsb.Cond

// SelectBuilder builds SELECT statements.
type SelectBuilder = hsb.SelectBuilder

// InsertBuilder builds INSERT statements.
type InsertBuilder = hsb.InsertBuilder

// UpdateBuilder builds UPDATE statements.
type UpdateBuilder = hsb.UpdateBuilder

// DeleteBuilder builds DELETE statements.
type DeleteBuilder = hsb.DeleteBuilder

const (
	// MySQL is the flavor for MySQL databases.
	MySQL Flavor = hsb.MySQL
	// PostgreSQL is the flavor for PostgreSQL databases.
	PostgreSQL Flavor = hsb.PostgreSQL
	// SQLite is the flavor for SQLite databases.
	SQLite Flavor = hsb.SQLite
	// SQLServer is the flavor for SQL Server databases.
	SQLServer Flavor = hsb.SQLServer
	// CQL is the flavor for Cassandra Query Language.
	CQL Flavor = hsb.CQL
	// ClickHouse is the flavor for ClickHouse databases.
	ClickHouse Flavor = hsb.ClickHouse
	// Presto is the flavor for Presto databases.
	Presto Flavor = hsb.Presto
	// Oracle is the flavor for Oracle databases.
	Oracle Flavor = hsb.Oracle
	// Informix is the flavor for Informix databases.
	Informix Flavor = hsb.Informix
	// Doris is the flavor for Doris databases.
	Doris Flavor = hsb.Doris
)
