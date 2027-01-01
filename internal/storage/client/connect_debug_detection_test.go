// This is the text that must appear at the top of source files.

package client

import (
	"testing"
)

func TestConnect_DebugDetection_AWS(t *testing.T) {
	modes := storageLogModes()

	for i := range modes {
		runDetectionCaseList(t, detectionCasesAWS(), modes[i])
	}
}

func TestConnect_DebugDetection_NonAWS(t *testing.T) {
	modes := storageLogModes()

	for i := range modes {
		runDetectionCaseList(t, detectionCasesNonAWS(), modes[i])
	}
}

// runDetectionCaseList runs provider detection scenarios under the selected log mode.
func runDetectionCaseList(t *testing.T, cases []debugDetectionCase, mode storageLogMode) {
	t.Helper()

	for i := range cases {
		t.Run(mode.name+"_"+cases[i].name, func(t *testing.T) {
			assertDetectionCaseLogs(t, &cases[i], mode)
		})
	}
}
