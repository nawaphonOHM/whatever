// This is the text that must appear at the top of source files.

package client

import (
	"testing"
)

func TestConnect_DebugCompat_GCSAndS3(t *testing.T) {
	modes := storageLogModes()

	for i := range modes {
		runCompatCaseList(t, compatMatrixCasesGCSAndS3(), modes[i])
	}
}

func TestConnect_DebugCompat_AWS(t *testing.T) {
	modes := storageLogModes()

	for i := range modes {
		runCompatCaseList(t, compatMatrixCasesAWS(), modes[i])
	}
}

// runCompatCaseList runs each compatibility scenario under the selected log mode.
func runCompatCaseList(t *testing.T, cases []debugCompatCase, mode storageLogMode) {
	t.Helper()

	for i := range cases {
		t.Run(mode.name+"_"+cases[i].name, func(t *testing.T) {
			assertCompatCaseLogs(t, &cases[i], mode)
		})
	}
}
