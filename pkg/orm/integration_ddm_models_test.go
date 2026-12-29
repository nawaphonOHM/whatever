//go:build testcontainers

package orm_test

import (
	"reflect"
	"time"

	"github.com/google/uuid"
	"github.com/nawaphonOHM/whatever/v3/pkg/orm"
)

type InterestVersion struct {
	CreatedDate time.Time `db:"created_date"`
	Value       float64   `db:"value"`
	Version     int32     `db:"version"`
	Identity    int32     `db:"identity"`
	IsUsed      bool      `db:"is_used"`
}

type Loan struct {
	Principal string `db:"principal"`
	Year      int32  `db:"year"`
	Month     int32  `db:"month"`
	Day       int32  `db:"day"`
	Number    int64  `db:"number"`
}

type Interest struct {
	Value       string    `db:"value"`
	CreatedTime string    `db:"created_time"`
	Identity    uuid.UUID `db:"identity"`
	Interest    float64   `db:"interest"`
	Year        int32     `db:"year"`
	Month       int32     `db:"month"`
	Day         int32     `db:"day"`
}

func (*InterestVersion) GetTableNameFor(reflect.Type) string { return "main.interest_version" }
func (*Loan) GetTableNameFor(reflect.Type) string            { return "main.loan" }
func (*Interest) GetTableNameFor(reflect.Type) string        { return "main.interest" }

type ddmModels struct {
	interestVersion *orm.Metadata[*InterestVersion]
	loan            *orm.Metadata[*Loan]
	interest        *orm.Metadata[*Interest]
}
