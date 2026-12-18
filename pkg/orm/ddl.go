package orm

import (
	"context"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/ddl"
	ddlc "github.com/nawaphonOHM/whatever/v3/internal/orm/ddl/config"
)

func ApplyDDL(ctx context.Context, provider Provider, tables ...TableSchema) (*DDLSession, error) {
	config, err := ddlc.LoadConfig()
	if err != nil {
		return nil, err
	}
	return ApplyDDLWithMode(ctx, provider, contracts.DDLMode(config.Mode), tables...)
}

func ApplyDDLWithMode(
	ctx context.Context, provider Provider, mode DDLMode, tables ...TableSchema,
) (*DDLSession, error) {
	manager, err := ddl.NewManager(provider, mode, tables...)
	if err != nil {
		return nil, err
	}
	return manager.Apply(ctx)
}
