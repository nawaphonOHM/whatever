package fieldmap

import (
	"reflect"
	"testing"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
	"github.com/stretchr/testify/require"
)

type (
	// sample is a mapped record with both exported and private fields.
	sample struct {
		Name string `db:"name"`
		priv string
		ID   int `db:"id"`
		Age  int `db:"age,omitempty"`
	}
	// fakeRow supplies column names to scan-target tests.
	fakeRow struct{ columns []string }
)

const (
	// initialID is the sample identifier before scanning.
	initialID = 7
	// updatedID is the identifier written through a scan target.
	updatedID = 8
	// testAge is the initial age of the sample record.
	testAge = 36
)

// TestColumnRejectsMissingTagAndUnexportedField checks column validation errors.
func TestColumnRejectsMissingTagAndUnexportedField(t *testing.T) {
	type missing struct{ Value string }

	field, _ := reflect.TypeFor[missing]().FieldByName("Value")
	_, err := Column(field)
	require.ErrorIs(t, err, contracts.ErrMissingDBTag)

	privateField, _ := reflect.TypeFor[sample]().FieldByName("priv")

	_, err = Column(privateField)
	require.ErrorIs(t, err, contracts.ErrUnexportedField)
	require.Empty(t, (sample{}).priv)
}

func TestColumnRejectsEmptyAndIgnoredTags(t *testing.T) {
	type tagged struct {
		Empty   string `db:""`
		Ignored string `db:"-"`
	}

	typeOf := reflect.TypeFor[tagged]()
	emptyField, _ := typeOf.FieldByName("Empty")
	_, err := Column(emptyField)
	require.ErrorIs(t, err, contracts.ErrMissingDBTag)

	ignoredField, _ := typeOf.FieldByName("Ignored")

	_, err = Column(ignoredField)
	require.ErrorIs(t, err, contracts.ErrIgnoredField)
}

// TestFieldsAcceptsPointerAndValueTypes checks that both forms yield the same fields.
func TestFieldsAcceptsPointerAndValueTypes(t *testing.T) {
	pointerFields, err := Fields(reflect.TypeFor[*sample]())
	require.NoError(t, err)

	valueFields, err := Fields(reflect.TypeFor[sample]())
	require.NoError(t, err)
	require.Equal(t, []string{"Name", "ID", "Age"}, fieldNames(pointerFields))
	require.Equal(t, fieldNames(pointerFields), fieldNames(valueFields))
}

// TestFieldsReportsMissingTag checks that an exported field requires a database tag.
func TestFieldsReportsMissingTag(t *testing.T) {
	type missing struct {
		NoTag string
		ID    int `db:"id"`
	}

	_, err := Fields(reflect.TypeFor[missing]())
	require.ErrorIs(t, err, contracts.ErrMissingDBTag)
}

// TestValues checks that mapped fields are read in mapping order.
func TestValues(t *testing.T) {
	instance := &sample{ID: initialID, Name: "Ada", Age: testAge}
	fields, err := Fields(reflect.TypeFor[*sample]())
	require.NoError(t, err)

	values, err := Values(instance, fields)
	require.NoError(t, err)
	require.Equal(t, []any{"Ada", initialID, testAge}, values)
}

// TestScanTargets checks that scan targets update the corresponding fields.
func TestScanTargets(t *testing.T) {
	instance := &sample{ID: initialID, Name: "Ada", Age: testAge}
	row := fakeRow{columns: []string{"name", "id"}}
	targets, err := ScanTargets(instance, row)
	require.NoError(t, err)
	require.Len(t, targets, 2)
	setTarget(t, targets, 0, "Grace")
	setTarget(t, targets, 1, updatedID)
	require.Equal(t, &sample{ID: updatedID, Name: "Grace", Age: testAge}, instance)
}

// TestScanTargetsRejectUnknownColumn checks that unmapped columns return an error.
func TestScanTargetsRejectUnknownColumn(t *testing.T) {
	_, err := ScanTargets(&sample{}, fakeRow{columns: []string{"missing"}})
	require.ErrorIs(t, err, contracts.ErrUnknownField)
}

// fieldNames extracts field names in their original order.
func fieldNames(fields []reflect.StructField) []string {
	names := make([]string, 0, len(fields))
	for i := range fields {
		names = append(names, fields[i].Name)
	}

	return names
}

// setTarget asserts the target type and writes a value through the target pointer.
func setTarget[T any](t *testing.T, targets []any, index int, value T) {
	t.Helper()

	target, ok := targets[index].(*T)
	require.True(t, ok)

	*target = value
}

// Columns returns the names supplied by the test row.
func (r fakeRow) Columns() []string { return r.columns }

// Scan implements the row interface without modifying its arguments.
func (fakeRow) Scan(...any) error { return nil }
