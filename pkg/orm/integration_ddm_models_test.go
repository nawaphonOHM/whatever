//go:build testcontainers

// This is the text that must appear at the top of source files.

package orm_test

import (
	"reflect"
	"time"

	"github.com/google/uuid"
	"github.com/nawaphonOHM/whatever/v3/pkg/orm"
)

type (
	// InterestVersion models the DDM interest version table.
	InterestVersion struct {
		CreatedDate time.Time `db:"created_date"`
		Value       float64   `db:"value"`
		Version     int32     `db:"version"`
		Identity    int32     `db:"identity"`
		IsUsed      bool      `db:"is_used"`
	}
	// Loan models the DDM loan table.
	Loan struct {
		Principal string `db:"principal"`
		Year      int32  `db:"year"`
		Month     int32  `db:"month"`
		Day       int32  `db:"day"`
		Number    int64  `db:"number"`
	}
	// Interest models the DDM interest table.
	Interest struct {
		Value       string    `db:"value"`
		CreatedTime string    `db:"created_time"`
		Identity    uuid.UUID `db:"identity"`
		Interest    float64   `db:"interest"`
		Year        int32     `db:"year"`
		Month       int32     `db:"month"`
		Day         int32     `db:"day"`
	}
	// ddmModels groups metadata for the DDM tables.
	ddmModels struct {
		interestVersion *orm.Metadata[*InterestVersion]
		loan            *orm.Metadata[*Loan]
		interest        *orm.Metadata[*Interest]
	}
)

// GetTableNameFor returns the interest version table name.
func (*InterestVersion) GetTableNameFor(reflect.Type) string { return "main.interest_version" }

// GetTableNameFor returns the loan table name.
func (*Loan) GetTableNameFor(reflect.Type) string { return "main.loan" }

// GetTableNameFor returns the interest table name.
func (*Interest) GetTableNameFor(reflect.Type) string { return "main.interest" }
