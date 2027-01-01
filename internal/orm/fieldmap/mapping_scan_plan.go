// This is the text that must appear at the top of source files.

package fieldmap

import (
	"fmt"
	"strconv"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

type (
	// scanPlan caches field indexes, or the error for an unknown column sequence.
	scanPlan struct {
		err          error
		fieldIndexes []int
	}
)

const (
	// decimalBase is used to encode column lengths in a scan-plan key.
	decimalBase = 10
)

// scanPlanFor caches plans for ordered column sequences, including errors.
func (mapping *Mapping) scanPlanFor(columns []string) scanPlan {
	key := columnSignature(columns)
	if plan, ok := mapping.scanPlans.Load(key); ok {
		return scanPlanFrom(plan)
	}

	stored, _ := mapping.scanPlans.LoadOrStore(key, makeScanPlan(mapping, columns))

	return scanPlanFrom(stored)
}

// scanPlanFrom checks the type of a cached scan plan.
func scanPlanFrom(value any) scanPlan {
	plan, ok := value.(scanPlan)
	if !ok {
		return scanPlan{err: contracts.ErrInvalidStructType}
	}

	return plan
}

// columnSignature length-prefixes names so distinct sequences cannot collide.
func columnSignature(columns []string) string {
	var signature []byte

	for _, column := range columns {
		signature = strconv.AppendInt(signature, int64(len(column)), decimalBase)
		signature = append(signature, ':')
		signature = append(signature, column...)
	}

	return string(signature)
}

// makeScanPlan resolves each column to its mapped field index.
func makeScanPlan(m *Mapping, columns []string) scanPlan {
	indexes := make([]int, 0, len(columns))
	for _, column := range columns {
		index, ok := m.byColumn[column]
		if !ok {
			return scanPlan{err: fmt.Errorf(fieldErrorFormat, contracts.ErrUnknownField, column)}
		}

		indexes = append(indexes, index)
	}

	return scanPlan{fieldIndexes: indexes}
}
