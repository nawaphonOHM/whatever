package fieldmap

import (
	"fmt"
	"strconv"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

const decimalBase = 10

type scanPlan struct {
	err          error
	fieldIndexes []int
}

func (m *Mapping) scanPlanFor(columns []string) scanPlan {
	key := columnSignature(columns)
	if plan, ok := m.scanPlans.Load(key); ok {
		return scanPlanFrom(plan)
	}
	stored, _ := m.scanPlans.LoadOrStore(key, makeScanPlan(m, columns))
	return scanPlanFrom(stored)
}

func scanPlanFrom(value any) scanPlan {
	plan, ok := value.(scanPlan)
	if !ok {
		return scanPlan{err: contracts.ErrInvalidStructType}
	}
	return plan
}

func columnSignature(columns []string) string {
	var signature []byte
	for _, column := range columns {
		signature = strconv.AppendInt(signature, int64(len(column)), decimalBase)
		signature = append(signature, ':')
		signature = append(signature, column...)
	}
	return string(signature)
}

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
