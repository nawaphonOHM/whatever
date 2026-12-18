package orm

import (
	"context"
	"reflect"
	"testing"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/catalog"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
	"github.com/stretchr/testify/require"
)

type ddlFacadeRecord struct {
	ID int `db:"id"`
}

func (*ddlFacadeRecord) GetTableNameFor(reflect.Type) string { return "ddl_facade_records" }

type ddlFacadeProvider struct{}

func (ddlFacadeProvider) Executor() contracts.Executor { return nil }
func (ddlFacadeProvider) Dialect() contracts.Dialect   { return nil }
func (ddlFacadeProvider) Inspector() catalog.Inspector { return nil }

func TestApplyDDLWithModeNoneReturnsClosableSession(t *testing.T) {
	metadata, err := NewTable(&ddlFacadeRecord{}).PrimaryKey("ID").Build()
	require.NoError(t, err)
	session, err := ApplyDDLWithMode(context.Background(), ddlFacadeProvider{}, DDLNone, metadata)
	require.NoError(t, err)
	require.NotNil(t, session)
	require.NoError(t, session.Close(context.Background()))
}

func TestApplyDDLReadsInvalidEnvironmentMode(t *testing.T) {
	t.Setenv("OHM9996_ORM_DDL_MODE", "invalid")
	_, err := ApplyDDL(context.Background(), ddlFacadeProvider{})
	require.ErrorIs(t, err, ErrInvalidDDLMode)
}

func TestApplyDDLWithModeRejectsNilProvider(t *testing.T) {
	_, err := ApplyDDLWithMode(context.Background(), nil, DDLNone)
	require.ErrorIs(t, err, ErrNilProvider)
}

func TestApplyDDLWithoutTablesReturnsTypedError(t *testing.T) {
	t.Setenv("OHM9996_ORM_DDL_MODE", "none")
	session, err := ApplyDDL(context.Background(), ddlFacadeProvider{})
	require.ErrorIs(t, err, ErrNoTables)
	require.Nil(t, session)
}
