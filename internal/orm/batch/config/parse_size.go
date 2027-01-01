// This is the text that must appear at the top of source files.

package config

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

const (
	// decimalBase is the base accepted for the numeric portion of a size.
	decimalBase = 10
	// uint64BitSize limits parsing to an unsigned 64-bit integer.
	uint64BitSize = 64
	// binaryUnitShift converts between adjacent binary byte units.
	binaryUnitShift = 10
	// megaUnitScale counts binary shifts for megabytes.
	megaUnitScale = 2
	// gigaUnitScale counts binary shifts for gigabytes.
	gigaUnitScale = 3
	// digits identifies the numeric prefix of a size.
	digits = "0123456789"
)

// ParseSize parses a positive byte count with an optional binary KB, MB, or GB suffix.
// Both SI-style and IEC-style suffixes use powers of 1024.
func ParseSize(value string) (int64, error) {
	parsed, multiplier, ok := parseSizeParts(strings.TrimSpace(value))
	if !ok {
		return 0, invalidSize(value)
	}

	return scaledSize(value, parsed, multiplier)
}

// splitSize separates the leading decimal digits from the trimmed unit suffix.
func splitSize(value string) (number, unit string) {
	index := len(value) - len(strings.TrimLeft(value, digits))
	return value[:index], strings.TrimSpace(value[index:])
}

// parseSizeParts parses the numeric prefix and resolves its unit multiplier.
func parseSizeParts(value string) (uint64, uint64, bool) {
	number, unit := splitSize(value)

	parsed, err := strconv.ParseUint(number, decimalBase, uint64BitSize)
	if err != nil {
		return 0, 0, false
	}

	multiplier, ok := unitMultiplier(unit)

	return parsed, multiplier, ok
}

// scaledSize rejects zero and values that cannot fit in a signed byte count.
// The multiplier is positive because it comes from unitMultiplier.
func scaledSize(value string, parsed, multiplier uint64) (int64, error) {
	if parsed == 0 {
		return 0, invalidSize(value)
	}

	if parsed > math.MaxInt64/multiplier {
		return 0, invalidSize(value)
	}

	return int64(parsed * multiplier), nil
}

// invalidSize associates a rejected value with the read batch size sentinel.
func invalidSize(value string) error {
	return fmt.Errorf("%w: %q", contracts.ErrInvalidReadBatchSize, value)
}

// unitMultiplier resolves supported case-insensitive byte units to powers of 1024.
func unitMultiplier(unit string) (uint64, bool) {
	multiplier, ok := map[string]uint64{
		"": 1, "B": 1, "KB": 1 << binaryUnitShift, "KIB": 1 << binaryUnitShift,
		"MB": 1 << (megaUnitScale * binaryUnitShift), "MIB": 1 << (megaUnitScale * binaryUnitShift),
		"GB": 1 << (gigaUnitScale * binaryUnitShift), "GIB": 1 << (gigaUnitScale * binaryUnitShift),
	}[strings.ToUpper(unit)]

	return multiplier, ok
}
