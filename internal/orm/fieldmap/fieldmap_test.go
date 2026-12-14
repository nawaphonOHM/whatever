package fieldmap

import (
	"errors"
	"reflect"
	"testing"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
	"github.com/stretchr/testify/require"
)

const (
	initialID = 7
	updatedID = 8
	testAge   = 36
)

type sample struct {
	Name string `db:"name"`
	priv string
	ID   int `db:"id"`
	Age  int `db:"age,omitempty"`
}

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

func TestFieldsAcceptsPointerAndValueTypes(t *testing.T) {
	pointerFields, err := Fields(reflect.TypeFor[*sample]())
	require.NoError(t, err)
	valueFields, err := Fields(reflect.TypeFor[sample]())
	require.NoError(t, err)
	require.Equal(t, []string{"Name", "ID", "Age"}, fieldNames(pointerFields))
	require.Equal(t, fieldNames(pointerFields), fieldNames(valueFields))
}

func TestFieldsReportsMissingTag(t *testing.T) {
	type missing struct {
		NoTag string
		ID    int `db:"id"`
	}
	_, err := Fields(reflect.TypeFor[missing]())
	require.ErrorIs(t, err, contracts.ErrMissingDBTag)
}

func fieldNames(fields []reflect.StructField) []string {
	names := make([]string, 0, len(fields))
	for _, field := range fields {
		names = append(names, field.Name)
	}
	return names
}

func TestValues(t *testing.T) {
	instance := &sample{ID: initialID, Name: "Ada", Age: testAge}
	fields, err := Fields(reflect.TypeFor[*sample]())
	require.NoError(t, err)
	values, err := Values(instance, fields)
	require.NoError(t, err)
	require.Equal(t, []any{"Ada", initialID, testAge}, values)
}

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

func setTarget[T any](t *testing.T, targets []any, index int, value T) {
	t.Helper()
	target, ok := targets[index].(*T)
	require.True(t, ok)
	*target = value
}

func TestScanTargetsRejectUnknownColumn(t *testing.T) {
	_, err := ScanTargets(&sample{}, fakeRow{columns: []string{"missing"}})
	require.True(t, errors.Is(err, contracts.ErrUnknownField))
}

type fakeRow struct{ columns []string }

func (r fakeRow) Columns() []string { return r.columns }
func (fakeRow) Scan(...any) error   { return nil }
