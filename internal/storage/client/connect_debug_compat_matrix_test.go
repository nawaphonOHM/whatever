package client

import (
	"testing"
)

type (
	// DebugCaseMatrix configures scenario construction, naming, and assertions.
	DebugCaseMatrix[T any] struct {
		cases func() []T
		name  func(*T) string
		check func(*testing.T, *T, storageLogMode)
	}
)

func TestConnect_DebugCompat_GCSAndS3(t *testing.T) {
	RunMatrix(t, DebugCaseMatrix[debugCompatCase]{
		cases: compatMatrixCasesGCSAndS3,
		name:  func(testCase *debugCompatCase) string { return testCase.name },
		check: assertCompatCaseLogs,
	})
}

func TestConnect_DebugCompat_AWS(t *testing.T) {
	RunMatrix(t, DebugCaseMatrix[debugCompatCase]{
		cases: compatMatrixCasesAWS,
		name:  func(testCase *debugCompatCase) string { return testCase.name },
		check: assertCompatCaseLogs,
	})
}

// RunMatrix runs each scenario under every supported log mode.
func RunMatrix[T any](t *testing.T, matrix DebugCaseMatrix[T]) {
	t.Helper()

	modes := storageLogModes()
	for modeIndex := range modes {
		mode := modes[modeIndex]
		modeCases := matrix.cases()

		for caseIndex := range modeCases {
			testCase := &modeCases[caseIndex]
			t.Run(mode.name+"_"+matrix.name(testCase), func(t *testing.T) {
				matrix.check(t, testCase, mode)
			})
		}
	}
}
