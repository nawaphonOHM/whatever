// This is the text that must appear at the top of source files.

package rest_test

import (
	"testing"

	"github.com/nawaphonOHM/whatever/v3/pkg/rest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The builder retains metadata and both registrations across chained calls.
func TestNewBluePrint_BuildersAndAccessors(t *testing.T) {
	reg1 := &rest.RRestAPIRegistration{
		Prefix: "/v1",
		Apis:   []*rest.ExportableAPI{{Path: "/users", Method: rest.GET}},
	}
	reg2 := &rest.RRestAPIRegistration{
		Prefix: "/v2",
		Apis:   []*rest.ExportableAPI{{Path: "/items", Method: rest.POST}},
	}

	meta := rest.NewMeta()
	bp := rest.NewBluePrint().
		WithMeta(meta).
		WithAPIs(reg1).
		AddAPIs(reg2)

	assert.Same(t, meta, bp.Meta())

	apis := bp.Apis()
	require.Len(t, apis, 2)
	assert.Same(t, reg1, apis[0])
	assert.Same(t, reg2, apis[1])
}

// Accessors on a nil blueprint return nil rather than panicking.
func TestNewBluePrint_NilSafety(t *testing.T) {
	var nilBP *rest.BluePrint

	assert.Nil(t, nilBP.Meta())
	assert.Nil(t, nilBP.Apis())
}
