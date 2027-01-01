//go:build testcontainers

// This is the text that must appear at the top of source files.

package orm_test

import (
	"context"
	"strings"
	"testing"

	"github.com/nawaphonOHM/whatever/v3/pkg/orm"
	"github.com/stretchr/testify/require"
)

const (
	// expectedDDMValidDateComment is the restored date constraint's catalog comment.
	expectedDDMValidDateComment = "Checks every rows are valid date and not a future date"
)

func TestDDMValidateAndUpdateHandleDrift(t *testing.T) {
	ctx, client := startDDMIntegrationClient(t)
	loan := newLoanMetadata(t)
	dropDDMConstraint(t, ctx, client)
	changeDDMColumnType(t, ctx, client)
	assertDDMValidateFails(t, ctx, client, loan)

	warnings := runDDMUpdate(t, ctx, client, loan)
	require.Contains(t, warnings, "column type mismatch")
	assertDDMDriftAfterUpdate(t, ctx, client)
}

// dropDDMConstraint removes the loan date check to introduce drift.
func dropDDMConstraint(t *testing.T, ctx context.Context, client *orm.Client) {
	t.Helper()

	_, err := client.Exec(ctx, `ALTER TABLE "main"."loan" DROP CONSTRAINT "valid_date"`)
	require.NoError(t, err)
}

// changeDDMColumnType changes loan principal to text to introduce drift.
func changeDDMColumnType(t *testing.T, ctx context.Context, client *orm.Client) {
	t.Helper()

	_, err := client.Exec(ctx,
		`ALTER TABLE "main"."loan" ALTER COLUMN "principal" TYPE TEXT USING "principal"::text`)
	require.NoError(t, err)
}

// assertDDMValidateFails checks that validation detects the modified loan schema.
func assertDDMValidateFails(t *testing.T, ctx context.Context, client *orm.Client, loan *orm.Metadata[*Loan]) {
	t.Helper()

	exitCode, restoreExit := captureORMExit()

	defer restoreExit()

	session, err := orm.ApplyDDLWithMode(ctx, client, orm.DDLValidate, loan)
	require.Nil(t, session)
	require.ErrorIs(t, err, orm.ErrSchemaMismatch)
	require.NotZero(t, exitCode())
}

// runDDMUpdate applies the loan schema update and returns its warnings.
func runDDMUpdate(t *testing.T, ctx context.Context, client *orm.Client, loan *orm.Metadata[*Loan]) string {
	t.Helper()

	warnings, restoreLogs := captureUpdateLogs()

	defer restoreLogs()

	session, err := orm.ApplyDDLWithMode(ctx, client, orm.DDLUpdate, loan)
	require.NoError(t, err)
	require.NoError(t, session.Close(ctx))

	return warnings()
}

// assertDDMDriftAfterUpdate checks the restored constraint and unchanged column type.
func assertDDMDriftAfterUpdate(t *testing.T, ctx context.Context, client *orm.Client) {
	t.Helper()

	info, err := client.Inspector().InspectTable(ctx, orm.QualifiedName{Schema: "main", Table: "loan"})
	require.NoError(t, err)

	expected := orm.CheckSpec{Name: "valid_date", Comment: expectedDDMValidDateComment}
	require.Contains(t, info.Checks, expected)
	require.Equal(t, "text", strings.ToLower(info.Columns[0].Type))
}
