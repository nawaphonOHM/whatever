package config

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

const (
	decimalBase     = 10
	uint64BitSize   = 64
	binaryUnitShift = 10
	gigaUnitScale   = 3
	digits          = "0123456789"
)

func ParseSize(value string) (int64, error) {
	parsed, multiplier, ok := parseSizeParts(strings.TrimSpace(value))
	if !ok {
		return 0, invalidSize(value)
	}
	return scaledSize(value, parsed, multiplier)
}

func splitSize(value string) (number, unit string) {
	index := len(value) - len(strings.TrimLeft(value, digits))
	return value[:index], strings.TrimSpace(value[index:])
}

func parseSizeParts(value string) (parsed, multiplier uint64, ok bool) {
	number, unit := splitSize(value)
	parsed, err := strconv.ParseUint(number, decimalBase, uint64BitSize)
	if err != nil {
		return 0, 0, false
	}
	multiplier, ok = unitMultiplier(unit)
	return parsed, multiplier, ok
}

func scaledSize(value string, parsed, multiplier uint64) (int64, error) {
	if parsed == 0 {
		return 0, invalidSize(value)
	}
	if parsed > math.MaxInt64/multiplier {
		return 0, invalidSize(value)
	}
	return int64(parsed * multiplier), nil
}

func invalidSize(value string) error {
	return fmt.Errorf("%w: %q", contracts.ErrInvalidReadBatchSize, value)
}

func unitMultiplier(unit string) (uint64, bool) {
	multiplier, ok := map[string]uint64{
		"": 1, "B": 1, "KB": 1 << binaryUnitShift, "KIB": 1 << binaryUnitShift,
		"MB": 1 << (2 * binaryUnitShift), "MIB": 1 << (2 * binaryUnitShift),
		"GB": 1 << (gigaUnitScale * binaryUnitShift), "GIB": 1 << (gigaUnitScale * binaryUnitShift),
	}[strings.ToUpper(unit)]
	return multiplier, ok
}
