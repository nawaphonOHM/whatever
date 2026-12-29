//go:build testcontainers

package orm_test

import (
	"cmp"
	"context"
	"slices"
	"testing"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/catalog"
	"github.com/nawaphonOHM/whatever/v3/pkg/orm"
	"github.com/nawaphonOHM/whatever/v3/pkg/testcontainers/postgres"
	"github.com/stretchr/testify/require"
)

func TestDDMCreateModeMatchesInitScriptCatalog(t *testing.T) {
	initialized := startDDMContainer(t)
	generated := startFreshDDLContainer(t)
	models := newDDMModels(t)
	createDDMSchema(t, generated.ctx, generated.client, models)
	compareDDMCatalogs(t, ddmCatalogPair{initialized: initialized, generated: generated}, models)
}

type ddmContainer struct {
	client *orm.Client
	ctx    context.Context
}

type ddmCatalogPair struct {
	initialized ddmContainer
	generated   ddmContainer
}

func startDDMContainer(t *testing.T) ddmContainer {
	ctx, client := startDDMIntegrationClient(t)
	return ddmContainer{client: client, ctx: ctx}
}

func startFreshDDLContainer(t *testing.T) ddmContainer {
	ctx, client := startIntegrationClientWithOptions(t, postgres.WithImage("postgres:18-alpine"))
	return ddmContainer{client: client, ctx: ctx}
}

func createDDMSchema(t *testing.T, ctx context.Context, client *orm.Client, models ddmModels) {
	t.Helper()
	session, err := orm.ApplyDDLWithMode(ctx, client, orm.DDLCreate, ddmTables(models)...)
	require.NoError(t, err)
	require.NoError(t, session.Close(ctx))
	validateDDMTableSet(t, ctx, client, models)
}

func compareDDMCatalogs(t *testing.T, containers ddmCatalogPair, models ddmModels) {
	t.Helper()
	for _, metadata := range ddmTables(models) {
		name := metadata.QualifiedName()
		fromInit, err := containers.initialized.client.Inspector().InspectTable(containers.initialized.ctx, name)
		require.NoError(t, err)
		fromCreate, err := containers.generated.client.Inspector().InspectTable(containers.generated.ctx, name)
		require.NoError(t, err)
		canonicalizeCatalogColumns(fromInit, fromCreate)
		require.Equal(t, fromInit, fromCreate, "catalog differs for %s", metadata.TableName())
	}
}

func canonicalizeCatalogColumns(catalogs ...*catalog.TableInfo) {
	for _, info := range catalogs {
		slices.SortFunc(info.Columns, func(left, right catalog.ColumnInfo) int {
			return cmp.Compare(left.Name, right.Name)
		})
	}
}

func validateDDMTableSet(t *testing.T, ctx context.Context, client *orm.Client, models ddmModels) {
	t.Helper()
	session, err := orm.ApplyDDLWithMode(ctx, client, orm.DDLValidate, ddmTables(models)...)
	require.NoError(t, err)
	require.NoError(t, session.Close(ctx))
}

func ddmTables(models ddmModels) []orm.TableSchema {
	return []orm.TableSchema{models.interestVersion, models.loan, models.interest}
}
