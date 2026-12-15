package config

import (
	"testing"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
	"github.com/stretchr/testify/require"
)

const (
	testPlainBytes = int64(64)
	testTwoKB      = int64(2 * 1 << 10)
	testThreeMiB   = int64(3 * 1 << 20)
	testOneGB      = int64(1 << 30)
)

func TestLoadConfigDefaultsToTwentyMegabytes(t *testing.T) {
	t.Setenv("OHM9996_ORM_READ_BATCH_SIZE", "")
	config, err := LoadConfig("missing-batch-config.env")
	require.NoError(t, err)
	require.Equal(t, "20MB", config.ReadBatchSize)
	bytes, err := config.Bytes()
	require.NoError(t, err)
	require.Equal(t, DefaultReadBatchBytes, bytes)
}

func TestParseSizeSupportsBinaryUnits(t *testing.T) {
	tests := map[string]int64{"64": testPlainBytes, "2KB": testTwoKB, "3MiB": testThreeMiB, "1GB": testOneGB}
	for value, expected := range tests {
		t.Run(value, func(t *testing.T) {
			actual, err := ParseSize(value)
			require.NoError(t, err)
			require.Equal(t, expected, actual)
		})
	}
}

func TestParseSizeRejectsInvalidValues(t *testing.T) {
	for _, value := range []string{"", "0", "-1", "1.5MB", "1TB", "18446744073709551615GB"} {
		_, err := ParseSize(value)
		require.ErrorIs(t, err, contracts.ErrInvalidReadBatchSize)
	}
}

func TestLoadConfigRejectsInvalidSize(t *testing.T) {
	t.Setenv("OHM9996_ORM_READ_BATCH_SIZE", "wat")
	_, err := LoadConfig("missing-batch-config.env")
	require.ErrorIs(t, err, contracts.ErrInvalidReadBatchSize)
}
