// This is the text that must appear at the top of source files.

package rest

import (
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestStartREST_GroupLifecycleErrors(t *testing.T) {
	t.Run("MixedAPIGroups", testPublicMixedAPIGroups)
	t.Run("InvalidRegistrationGroup", testPublicInvalidRegistrationGroup)
	t.Run("NilRegistrationGroup", testPublicNilRegistrationGroup)
}

// makeGroupBlueprint creates a blueprint with one GET route in the given API group.
func makeGroupBlueprint(group APIGroup, path Pathz) *BluePrint {
	api := &ExportableAPI{Path: path, Method: GET, Handler: func(Context) Response { return OK("ok") }}
	return NewBluePrint().WithAPIs(&RRestAPIRegistration{Group: group, Apis: []*ExportableAPI{api}})
}

// testPublicMixedAPIGroups checks that mixing standard and raw groups is rejected.
func testPublicMixedAPIGroups(t *testing.T) {
	buf, reset := setupTestLogger(t)
	defer reset()

	t.Setenv(envGinMode, gin.TestMode)

	regStd := &RRestAPIRegistration{Group: APIGroupStandard, Apis: []*ExportableAPI{
		{Path: "/std", Method: GET, Handler: func(Context) Response { return OK("std") }},
	}}
	regRaw := &RRestAPIRegistration{Group: APIGroupRaw, Apis: []*ExportableAPI{
		{Path: "/raw", Method: GET, Handler: func(Context) Response { return OK("raw") }},
	}}
	bp := NewBluePrint().WithAPIs(regStd, regRaw)

	require.ErrorIs(t, startRESTWithTimeout(t, bp), ErrMixedAPIGroups)
	assertPublicRouteRegError(t, buf.Bytes(), "cannot mix standard and raw")
}

// testPublicInvalidRegistrationGroup checks that an invalid API group is rejected.
func testPublicInvalidRegistrationGroup(t *testing.T) {
	buf, reset := setupTestLogger(t)
	defer reset()

	t.Setenv(envGinMode, gin.TestMode)

	bp := makeGroupBlueprint("invalid_group", "/test")

	require.ErrorIs(t, startRESTWithTimeout(t, bp), ErrInvalidRegistrationGroup)
	assertPublicRouteRegError(t, buf.Bytes(), "invalid API registration group")
}

// testPublicNilRegistrationGroup checks that a nil API registration is rejected.
func testPublicNilRegistrationGroup(t *testing.T) {
	buf, reset := setupTestLogger(t)
	defer reset()

	t.Setenv(envGinMode, gin.TestMode)

	bp := NewBluePrint().WithAPIs(nil)

	require.ErrorIs(t, startRESTWithTimeout(t, bp), ErrNilRegistration)
	assertPublicRouteRegError(t, buf.Bytes(), "registration cannot be nil")
}
