// This is the text that must appear at the top of source files.

package orm

import (
	"reflect"
	"testing"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/catalog"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
	"github.com/stretchr/testify/require"
)

type (
	// ddlFacadeRecord is a minimal model for exercising the DDL facade.
	ddlFacadeRecord struct {
		ID int `db:"id"`
	}
	// ddlFacadeProvider supplies empty services for facade validation tests.
	ddlFacadeProvider struct{}
)

// GetTableNameFor returns the fixture's table name.
func (*ddlFacadeRecord) GetTableNameFor(reflect.Type) string { return "ddl_facade_records" }

// Executor returns the fixture's executor.
func (ddlFacadeProvider) Executor() contracts.Executor { return nil }

// Dialect returns the fixture's dialect.
func (ddlFacadeProvider) Dialect() contracts.Dialect { return nil }

// Inspector returns the fixture's inspector.
func (ddlFacadeProvider) Inspector() catalog.Inspector { return nil }

func TestApplyDDLWithModeNoneReturnsClosableSession(t *testing.T) {
	metadata, err := NewTable(&ddlFacadeRecord{}).PrimaryKey("ID").Build()
	require.NoError(t, err)

	session, err := ApplyDDLWithMode(t.Context(), ddlFacadeProvider{}, DDLNone, metadata)
	require.NoError(t, err)
	require.NotNil(t, session)
	require.NoError(t, session.Close(t.Context()))
}

func TestApplyDDLReadsInvalidEnvironmentMode(t *testing.T) {
	t.Setenv("OHM9996_ORM_DDL_MODE", "invalid")

	_, err := ApplyDDL(t.Context(), ddlFacadeProvider{})
	require.ErrorIs(t, err, ErrInvalidDDLMode)
}

func TestApplyDDLWithModeRejectsNilProvider(t *testing.T) {
	_, err := ApplyDDLWithMode(t.Context(), nil, DDLNone)
	require.ErrorIs(t, err, ErrNilProvider)
}

func TestApplyDDLWithoutTablesReturnsTypedError(t *testing.T) {
	t.Setenv("OHM9996_ORM_DDL_MODE", "none")

	session, err := ApplyDDL(t.Context(), ddlFacadeProvider{})
	require.ErrorIs(t, err, ErrNoTables)
	require.Nil(t, session)
}
