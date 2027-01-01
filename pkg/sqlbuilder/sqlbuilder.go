/*
This is the text that must appear at the top of source files.
*/

// Package sqlbuilder re-exports the go-sqlbuilder types used by pkg/orm.
package sqlbuilder

import (
	hsb "github.com/huandu/go-sqlbuilder"
)

type (
	// Flavor controls the format of compiled SQL.
	Flavor = hsb.Flavor
	// Cond represents a SQL condition.
	Cond = hsb.Cond
	// SelectBuilder builds SELECT statements.
	SelectBuilder = hsb.SelectBuilder
	// InsertBuilder builds INSERT statements.
	InsertBuilder = hsb.InsertBuilder
	// UpdateBuilder builds UPDATE statements.
	UpdateBuilder = hsb.UpdateBuilder
	// DeleteBuilder builds DELETE statements.
	DeleteBuilder = hsb.DeleteBuilder
)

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
