/*
This is the text that must appear at the top of source files.
*/

package core_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

type (
	// harnessTestCase describes a line and whether it is test harness output.
	harnessTestCase struct {
		name     string
		line     string
		expected bool
	}
)

func TestIsTestHarnessLine_Positive(t *testing.T) {
	cases := harnessPositiveTestCases()
	for i := range cases {
		tt := &cases[i]
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, isTestHarnessLine(tt.line))
		})
	}
}

func TestIsTestHarnessLine_Negative(t *testing.T) {
	cases := harnessNegativeTestCases()
	for i := range cases {
		tt := &cases[i]
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, isTestHarnessLine(tt.line))
		})
	}
}

// isBasicEmptyOrPass recognizes empty lines and the final pass marker.
func isBasicEmptyOrPass(s string) bool {
	if s == "" {
		return true
	}

	return s == "PASS"
}

// isHarnessPrefix recognizes test run and result prefixes.
func isHarnessPrefix(s string) bool {
	if strings.HasPrefix(s, "===") {
		return true
	}

	return strings.HasPrefix(s, "---")
}

// isCoverageReportLine recognizes Go test coverage output.
func isCoverageReportLine(s string) bool {
	if s == "coverage: [no statements]" {
		return true
	}

	return strings.HasPrefix(s, "coverage: ") && strings.Contains(s, "% of statements")
}

// isTestHarnessLine distinguishes test harness output from log lines.
func isTestHarnessLine(s string) bool {
	return isBasicEmptyOrPass(s) || isHarnessPrefix(s) || isCoverageReportLine(s)
}

// harnessPositiveTestCases supplies recognized harness lines.
func harnessPositiveTestCases() []harnessTestCase {
	return []harnessTestCase{
		{name: "empty line", line: "", expected: true},
		{name: "pass line", line: "PASS", expected: true},
		{name: "run prefix", line: "=== RUN   TestFoo", expected: true},
		{name: "pass prefix", line: "--- PASS: TestFoo (0.00s)", expected: true},
		{name: "coverage report", line: "coverage: 14.6% of statements", expected: true},
		{name: "coverage zero percent", line: "coverage: 0.0% of statements", expected: true},
		{name: "coverage with coverpkg", line: "coverage: 14.6% of statements in ./...", expected: true},
		{name: "coverage no statements", line: "coverage: [no statements]", expected: true},
	}
}

// harnessNegativeTestCases supplies lines that are not harness output.
func harnessNegativeTestCases() []harnessTestCase {
	return []harnessTestCase{
		{name: "plain text log", line: "INFO loading REST configuration", expected: false},
		{name: "plain text error", line: "failed to connect to mongodb", expected: false},
		{name: "plain text with coverage prefix", line: "coverage: computing totals", expected: false},
		{name: "json log line", line: `{"severity":"INFO","message":"test"}`, expected: false},
	}
}
