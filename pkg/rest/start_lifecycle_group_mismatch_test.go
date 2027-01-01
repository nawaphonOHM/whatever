// This is the text that must appear at the top of source files.

package rest

import (
	"testing"
)

func TestStartREST_APIGroupEnvIgnored(t *testing.T) {
	t.Run("StdEnv_RawBlueprint_Ignored", testPublicEnvIgnoredRawBlueprint)
	t.Run("RawEnv_StdBlueprint_Ignored", testPublicEnvIgnoredStdBlueprint)
	t.Run("RawEnv_DefaultBlueprint_Ignored", testPublicEnvIgnoredDefaultBlueprint)
	t.Run("InvalidEnv_Blueprint_Ignored", testPublicEnvIgnoredInvalidEnv)
}

// testPublicEnvIgnoredRawBlueprint checks that a standard environment does not override a raw group.
func testPublicEnvIgnoredRawBlueprint(t *testing.T) {
	port := getFreePort(t)
	setStartEnv(t, port)
	t.Setenv(envAPIGroup, testGroupStd)

	bp := makeGroupBlueprint(APIGroupRaw, testCustomPath)
	errCh := startRESTAsync(t, bp)
	baseURL := testBaseURL(port)

	assertStatusOK(t, baseURL+testCustomPath)
	cancelAndWait(t, errCh)
}

// testPublicEnvIgnoredStdBlueprint checks that a raw environment does not override a standard group.
func testPublicEnvIgnoredStdBlueprint(t *testing.T) {
	port := getFreePort(t)
	setStartEnv(t, port)
	t.Setenv(envAPIGroup, testGroupRaw)

	bp := makeGroupBlueprint(APIGroupStandard, testCustomPath)
	errCh := startRESTAsync(t, bp)
	baseURL := testBaseURL(port)

	assertStatusOK(t, baseURL+"/api"+testCustomPath)
	cancelAndWait(t, errCh)
}

// testPublicEnvIgnoredDefaultBlueprint checks that a raw environment does not override the default group.
func testPublicEnvIgnoredDefaultBlueprint(t *testing.T) {
	port := getFreePort(t)
	setStartEnv(t, port)
	t.Setenv(envAPIGroup, testGroupRaw)

	bp := makeGroupBlueprint("", testCustomPath)
	errCh := startRESTAsync(t, bp)
	baseURL := testBaseURL(port)

	assertStatusOK(t, baseURL+"/api"+testCustomPath)
	cancelAndWait(t, errCh)
}

// testPublicEnvIgnoredInvalidEnv checks that an invalid environment does not override a raw group.
func testPublicEnvIgnoredInvalidEnv(t *testing.T) {
	port := getFreePort(t)
	setStartEnv(t, port)
	t.Setenv(envAPIGroup, "invalid_environment_group")

	bp := makeGroupBlueprint(APIGroupRaw, testCustomPath)
	errCh := startRESTAsync(t, bp)
	baseURL := testBaseURL(port)

	assertStatusOK(t, baseURL+testCustomPath)
	cancelAndWait(t, errCh)
}
