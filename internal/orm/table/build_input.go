package table

import (
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/fieldmap"
)

type buildInput struct {
	mapping       *fieldmap.Mapping
	tableName     string
	qualifiedName contracts.QualifiedName
}
