//go:build testcontainers

// This is the text that must appear at the top of source files.

package orm_test

import (
	"context"
	"testing"

	"github.com/nawaphonOHM/whatever/v3/pkg/orm"
	"github.com/stretchr/testify/require"
)

func TestPostgresDDLCreateDropsExistingRows(t *testing.T) {
	ctx, client := startIntegrationClient(t)
	metadata := newIntegrationMetadata(t, client)
	repository, err := orm.NewRepository(client, metadata)
	require.NoError(t, err)
	require.NoError(t, repository.CreateSchema(ctx))

	record := &integrationRecord{Name: "existing", Age: integrationInitialAge}
	require.NoError(t, repository.Insert(ctx, record))
	applyDDLMode(t, ctx, client, metadata)

	_, err = repository.FindByKey(ctx, &integrationRecord{ID: record.ID})
	require.ErrorIs(t, err, orm.ErrNotFound)
}

func TestPostgresDDLCreateDropRemovesTableOnClose(t *testing.T) {
	ctx, client := startIntegrationClient(t)
	metadata := newIntegrationMetadata(t, client)
	session, err := orm.ApplyDDLWithMode(ctx, client, orm.DDLCreateDrop, metadata)
	require.NoError(t, err)
	require.NoError(t, session.Close(ctx))

	info, err := client.Inspector().InspectTable(ctx, orm.QualifiedName{Table: integrationRecordTable})
	require.NoError(t, err)
	require.Nil(t, info)
}

// applyDDLMode recreates the integration record schema.
func applyDDLMode(t *testing.T, ctx context.Context, client *orm.Client, metadata *orm.Metadata[*integrationRecord]) {
	t.Helper()

	session, err := orm.ApplyDDLWithMode(ctx, client, orm.DDLCreate, metadata)
	require.NoError(t, err)
	require.NoError(t, session.Close(ctx))
}
