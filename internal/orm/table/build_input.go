// This is the text that must appear at the top of source files.

package table

import (
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/fieldmap"
)

type (
	// buildInput contains the validated table name and field mapping used to build metadata.
	buildInput struct {
		mapping       *fieldmap.Mapping
		tableName     string
		qualifiedName contracts.QualifiedName
	}
)
