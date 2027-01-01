// This is the text that must appear at the top of source files.

package config

import (
	"math"
	"testing"
)

const (
	// testSampleRateBelowZero lies just below the permitted sampling range.
	testSampleRateBelowZero = -0.01
	// testSampleRateAboveOne lies just above the permitted sampling range.
	testSampleRateAboveOne = 1.0001
	// testErrSampleRateRange identifies the validation error for an invalid rate.
	testErrSampleRateRange = "sample rate must be between 0.0 and 1.0"
)

// TestConfig_Validate_SampleRateValid tests valid boundary and interior sample rates.
func TestConfig_Validate_SampleRateValid(t *testing.T) {
	zeroRateCfg := validTestConfig()

	zeroRateCfg.SampleRate = MinSampleRate

	halfRateCfg := validTestConfig()

	halfRateCfg.SampleRate = testSampleRateHalf

	oneRateCfg := validTestConfig()

	oneRateCfg.SampleRate = MaxSampleRate

	runValidateCases(t, []*configValidateCase{
		{cfg: zeroRateCfg, name: "minimum rate 0.0", expectedErr: ""},
		{cfg: halfRateCfg, name: "intermediate rate 0.5", expectedErr: ""},
		{cfg: oneRateCfg, name: "maximum rate 1.0", expectedErr: ""},
	})
}

// TestConfig_Validate_SampleRateInvalid tests out of bounds, NaN, and Inf rates.
func TestConfig_Validate_SampleRateInvalid(t *testing.T) {
	negCfg := validTestConfig()

	negCfg.SampleRate = testSampleRateBelowZero

	highCfg := validTestConfig()

	highCfg.SampleRate = testSampleRateAboveOne

	nanCfg := validTestConfig()

	nanCfg.SampleRate = math.NaN()

	infCfg := validTestConfig()

	infCfg.SampleRate = math.Inf(1)

	runValidateCases(t, []*configValidateCase{
		{cfg: negCfg, name: "negative rate", expectedErr: testErrSampleRateRange},
		{cfg: highCfg, name: "rate above 1.0", expectedErr: testErrSampleRateRange},
		{cfg: nanCfg, name: "NaN rate", expectedErr: testErrSampleRateRange},
		{cfg: infCfg, name: "+Inf rate", expectedErr: testErrSampleRateRange},
	})
}
