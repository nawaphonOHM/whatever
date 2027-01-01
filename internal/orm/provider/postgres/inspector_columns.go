// This is the text that must appear at the top of source files.

package postgres

import (
	"context"
	"fmt"
	"strings"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/catalog"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

const (
	// columnsQuery reads column metadata in ordinal order for the selected table.
	columnsQuery = `
SELECT column_name, udt_name, is_nullable, is_identity, COALESCE(identity_generation, ''),
       COALESCE(column_default, ''),
       COALESCE(col_description(format('%I.%I', table_schema, table_name)::regclass, ordinal_position), '')
FROM information_schema.columns
WHERE table_schema = COALESCE(NULLIF($1, ''), current_schema()) AND table_name = $2
ORDER BY ordinal_position`
)

// inspectColumns reads and converts column metadata for a table.
func inspectColumns(ctx context.Context, executor contracts.Executor,
	table contracts.QualifiedName,
) ([]catalog.ColumnInfo, error) {

	var columns []catalog.ColumnInfo

	err := executor.Query(ctx, columnsQuery, []any{table.Schema, table.Table}, func(row contracts.Row) error {
		var name, databaseType, nullable, identity, generation, defaultSQL, comment string

		err := row.Scan(&name, &databaseType, &nullable, &identity, &generation, &defaultSQL, &comment)
		if err != nil {
			return fmt.Errorf("scan column for %q: %w", table.Table, err)
		}

		columns = append(columns, catalog.ColumnInfo{
			Name: name, Type: normalizePostgresType(databaseType),
			Nullable: strings.EqualFold(nullable, "YES"), Identity: postgresIdentity(identity, generation),
			HasDefault: defaultSQL != "", Comment: comment,
		})

		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("query columns for %q: %w", table.Table, err)
	}

	return columns, nil
}

// postgresIdentity converts information_schema identity attributes to an identity kind.
func postgresIdentity(identity, generation string) contracts.IdentityKind {
	if !strings.EqualFold(identity, "YES") {
		return contracts.IdentityNone
	}

	if strings.EqualFold(generation, "ALWAYS") {
		return contracts.IdentityAlways
	}

	return contracts.IdentityByDefault
}
