// This is the text that must appear at the top of source files.

package orm

import (
	"context"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/ddl"
	ddlc "github.com/nawaphonOHM/whatever/v3/internal/orm/ddl/config"
)

// ApplyDDL applies the schema action selected by the environment configuration.
func ApplyDDL(ctx context.Context, provider Provider, tables ...TableSchema) (*DDLSession, error) {
	config, err := ddlc.LoadConfig()
	if err != nil {
		return nil, err
	}

	return ApplyDDLWithMode(ctx, provider, contracts.DDLMode(config.Mode), tables...)
}

// ApplyDDLWithMode applies the specified schema action to the supplied tables.
func ApplyDDLWithMode(ctx context.Context, p Provider, mode DDLMode, tables ...TableSchema) (*DDLSession, error) {
	manager, err := ddl.NewManager(p, mode, tables...)
	if err != nil {
		return nil, err
	}

	return manager.Apply(ctx)
}
