//go:build testcontainers

// This is the text that must appear at the top of source files.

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

type (
	// ddmCatalogPair identifies the independently initialized and generated databases.
	ddmCatalogPair struct {
		initialized *orm.Client
		generated   *orm.Client
		tables      []orm.TableSchema
	}
)

func TestDDMCreateModeMatchesInitScriptCatalog(t *testing.T) {
	initializedCtx, initialized := startDDMIntegrationClient(t)
	generatedCtx, generated := startIntegrationClientWithOptions(t, postgres.WithImage("postgres:18-alpine"))
	models := newDDMModels(t)
	createDDMSchema(t, generatedCtx, generated, models)

	comparison := ddmCatalogPair{initialized: initialized, generated: generated, tables: ddmTables(models)}
	compareDDMCatalogs(t, initializedCtx, generatedCtx, comparison)
}

// createDDMSchema creates and validates the schema described by the DDM models.
func createDDMSchema(t *testing.T, ctx context.Context, client *orm.Client, models ddmModels) {
	t.Helper()

	session, err := orm.ApplyDDLWithMode(ctx, client, orm.DDLCreate, ddmTables(models)...)
	require.NoError(t, err)
	require.NoError(t, session.Close(ctx))
	validateDDMTableSet(t, ctx, client, models)
}

// compareDDMCatalogs compares each generated table with its initialized counterpart.
func compareDDMCatalogs(t *testing.T, initializedCtx, generatedCtx context.Context, clients ddmCatalogPair) {
	t.Helper()

	for _, metadata := range clients.tables {
		name := metadata.QualifiedName()
		fromInit, err := clients.initialized.Inspector().InspectTable(initializedCtx, name)
		require.NoError(t, err)

		fromCreate, err := clients.generated.Inspector().InspectTable(generatedCtx, name)
		require.NoError(t, err)
		canonicalizeCatalogColumns(fromInit, fromCreate)
		require.Equalf(t, fromInit, fromCreate, "catalog differs for %s", metadata.TableName())
	}
}

// canonicalizeCatalogColumns sorts columns by name before catalog comparison.
func canonicalizeCatalogColumns(catalogs ...*catalog.TableInfo) {
	for _, info := range catalogs {
		slices.SortFunc(info.Columns, func(left, right catalog.ColumnInfo) int {
			return cmp.Compare(left.Name, right.Name)
		})
	}
}

// validateDDMTableSet validates all DDM model tables against the database.
func validateDDMTableSet(t *testing.T, ctx context.Context, client *orm.Client, models ddmModels) {
	t.Helper()

	session, err := orm.ApplyDDLWithMode(ctx, client, orm.DDLValidate, ddmTables(models)...)
	require.NoError(t, err)
	require.NoError(t, session.Close(ctx))
}

// ddmTables returns the schemas used by DDM creation and validation.
func ddmTables(models ddmModels) []orm.TableSchema {
	return []orm.TableSchema{models.interestVersion, models.loan, models.interest}
}
