//go:build testcontainers

package orm_test

import (
	"testing"

	"github.com/nawaphonOHM/whatever/v3/pkg/orm"
	"github.com/stretchr/testify/require"
)

func TestDDMValidateMatchesInitScript(t *testing.T) {
	ctx, client := startDDMIntegrationClient(t)
	models := newDDMModels(t)
	session, err := orm.ApplyDDLWithMode(ctx, client, orm.DDLValidate,
		models.interestVersion, models.loan, models.interest)
	require.NoError(t, err)
	require.NoError(t, session.Close(ctx))
}
