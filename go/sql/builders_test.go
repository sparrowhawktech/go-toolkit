package sql_test

import (
	"bytes"
	"testing"

	"sparrowhawktech/toolkit/sql"
)

type builderRow struct {
	Id         *int64
	CustomerId *int64 `sql:"customer_id"`
	Name       *string
}

func TestForInsertWritesColumnsAndPlaceholders(t *testing.T) {
	buffer := &bytes.Buffer{}
	sql.ForInsert(builderRow{}, 0, buffer)
	if written := buffer.String(); written != "(Id, customer_id, Name) values($1, $2, $3)" {
		panic("ForInsert wrote " + written)
	}
}

func TestForUpdateWritesAssignmentsFromFirstNumber(t *testing.T) {
	buffer := &bytes.Buffer{}
	sql.ForUpdate(builderRow{}, 1, 2, buffer)
	if written := buffer.String(); written != "customer_id = $2, Name = $3" {
		panic("ForUpdate wrote " + written)
	}
}
