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
	const int64BitSize = 64

	number, unit := splitSize(strings.TrimSpace(value))

	parsed, err := strconv.ParseInt(number, decimalBase, int64BitSize)
	if err != nil {
		return 0, fmt.Errorf("%w: %q", contracts.ErrInvalidReadBatchSize, value)
	}

	multiplier, ok := unitMultiplier(unit)
	if !ok {
		return 0, fmt.Errorf("%w: %q", contracts.ErrInvalidReadBatchSize, value)
	}

	if parsed == 0 || parsed > math.MaxInt64/multiplier {
		return 0, fmt.Errorf("%w: %q", contracts.ErrInvalidReadBatchSize, value)
	}

	return parsed * multiplier, nil
}

// splitSize separates the leading decimal digits from the trimmed unit suffix.
func splitSize(value string) (number, unit string) {
	index := len(value) - len(strings.TrimLeft(value, digits))
	return value[:index], strings.TrimSpace(value[index:])
}

// unitMultiplier resolves supported case-insensitive byte units to powers of 1024.
func unitMultiplier(unit string) (int64, bool) {
	multiplier, ok := map[string]int64{
		"": 1, "B": 1, "KB": 1 << binaryUnitShift, "KIB": 1 << binaryUnitShift,
		"MB": 1 << (megaUnitScale * binaryUnitShift), "MIB": 1 << (megaUnitScale * binaryUnitShift),
		"GB": 1 << (gigaUnitScale * binaryUnitShift), "GIB": 1 << (gigaUnitScale * binaryUnitShift),
	}[strings.ToUpper(unit)]

	return multiplier, ok
}
