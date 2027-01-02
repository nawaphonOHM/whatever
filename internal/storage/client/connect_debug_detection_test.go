package client

import (
	"testing"
)

func TestConnect_DebugDetection_AWS(t *testing.T) {
	RunMatrix(t, DebugCaseMatrix[debugDetectionCase]{
		cases: detectionCasesAWS,
		name:  func(testCase *debugDetectionCase) string { return testCase.name },
		check: assertDetectionCaseLogs,
	})
}

func TestConnect_DebugDetection_NonAWS(t *testing.T) {
	RunMatrix(t, DebugCaseMatrix[debugDetectionCase]{
		cases: detectionCasesNonAWS,
		name:  func(testCase *debugDetectionCase) string { return testCase.name },
		check: assertDetectionCaseLogs,
	})
}
