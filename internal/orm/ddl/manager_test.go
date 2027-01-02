package ddl

import (
	"testing"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
	"github.com/stretchr/testify/require"
)

func TestNoneModeSkipsProviderAccess(t *testing.T) {
	provider := &fakeProvider{}
	manager, err := NewManager(provider, contracts.DDLNone, buildDDLRecord(t))
	require.NoError(t, err)

	session, err := manager.Apply(t.Context())
	require.NoError(t, err)
	require.NotNil(t, session)
	require.Zero(t, provider.executorRequests)
	require.Zero(t, provider.dialectRequests)
	require.Zero(t, provider.inspectorRequests)
	require.NoError(t, session.Close(t.Context()))
}

func TestNewManagerRejectsInvalidInputs(t *testing.T) {
	table := buildDDLRecord(t)
	require.Equal(t, modeNone, managerModeFor(contracts.DDLMode("bad")))

	_, err := NewManager(nil, contracts.DDLNone, table)
	require.ErrorIs(t, err, ErrNilProvider)

	_, err = NewManager(&fakeProvider{}, contracts.DDLNone)
	require.ErrorIs(t, err, ErrNoTables)

	_, err = NewManager(&fakeProvider{}, contracts.DDLMode("bad"), table)
	require.ErrorIs(t, err, contracts.ErrInvalidDDLMode)
}

func TestNewManagerRejectsMissingInspector(t *testing.T) {
	provider := &fakeProvider{executor: &fakeExecutor{}}
	_, err := NewManager(provider, contracts.DDLValidate, buildDDLRecord(t))
	require.ErrorIs(t, err, ErrNilInspector)
}
