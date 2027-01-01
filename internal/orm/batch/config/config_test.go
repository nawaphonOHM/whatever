// This is the text that must appear at the top of source files.

package config_test

import (
	"math"
	"testing"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/batch/config"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
	"github.com/stretchr/testify/require"
)

const (
	// testPlainBytes is a byte count without a suffix.
	testPlainBytes = int64(64)
	// testTwoKB is the binary byte count for 2KB.
	testTwoKB = int64(2 * 1 << 10)
	// testThreeMiB is the binary byte count for 3MiB.
	testThreeMiB = int64(3 * 1 << 20)
	// testOneGB is the binary byte count for 1GB.
	testOneGB = int64(1 << 30)
)

func TestLoadConfigDefaultsToTwentyMegabytes(t *testing.T) {
	t.Setenv("OHM9996_ORM_READ_BATCH_SIZE", "")

	cfg, err := config.LoadConfig("missing-batch-config.env")
	require.NoError(t, err)
	require.NotNil(t, cfg)
	require.Equal(t, "20MB", cfg.ReadBatchSize)

	bytes, err := cfg.Bytes()
	require.NoError(t, err)
	require.Equal(t, config.DefaultReadBatchBytes, bytes)
}

func TestParseSizeSupportsBinaryUnits(t *testing.T) {
	tests := map[string]int64{
		"64":                   testPlainBytes,
		"2KB":                  testTwoKB,
		"3MiB":                 testThreeMiB,
		"1GB":                  testOneGB,
		" 2 kiB ":              testTwoKB,
		"9223372036854775807":  math.MaxInt64,
		"9223372036854775807B": math.MaxInt64,
		"9007199254740991KB":   math.MaxInt64 - (1<<10 - 1),
		"9007199254740991KiB":  math.MaxInt64 - (1<<10 - 1),
		"8796093022207MB":      math.MaxInt64 - (1<<20 - 1),
		"8796093022207MiB":     math.MaxInt64 - (1<<20 - 1),
		"8589934591GB":         math.MaxInt64 - (1<<30 - 1),
		"8589934591GiB":        math.MaxInt64 - (1<<30 - 1),
	}

	for value, expected := range tests {
		t.Run(value, func(t *testing.T) {
			actual, err := config.ParseSize(value)
			require.NoError(t, err)
			require.Equal(t, expected, actual)
		})
	}
}

func TestParseSizeRejectsInvalidValues(t *testing.T) {
	for _, value := range []string{
		"", "0", "-1", "1.5MB", "1TB",
		"9223372036854775808", "9223372036854775808B",
		"9007199254740992KB", "9007199254740992KiB",
		"8796093022208MB", "8796093022208MiB",
		"8589934592GB", "8589934592GiB",
		"18014398509481984KB", "17592186044416MB", "17179869184GB",
		"18446744073709551615", "18446744073709551615GB", "18446744073709551616",
	} {
		t.Run(value, func(t *testing.T) {
			actual, err := config.ParseSize(value)
			require.ErrorIs(t, err, contracts.ErrInvalidReadBatchSize)
			require.Zero(t, actual)
		})
	}
}

func TestLoadConfigRejectsInvalidSize(t *testing.T) {
	t.Setenv("OHM9996_ORM_READ_BATCH_SIZE", "wat")

	cfg, err := config.LoadConfig("missing-batch-config.env")
	require.ErrorIs(t, err, contracts.ErrInvalidReadBatchSize)
	require.Nil(t, cfg)
}
