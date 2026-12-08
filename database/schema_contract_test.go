package database_test

import (
	"testing"

	sqlschema "entgo.io/ent/dialect/sql/schema"
	"user-management-go/ent/migrate"
)

// A nullable relationship must not silently become ON DELETE SET NULL after regeneration.
func TestBookingForeignKeysRestrictDeletion(t *testing.T) {
	count := 0
	for _, table := range migrate.Tables {
		for _, fk := range table.ForeignKeys {
			count++
			if fk.OnDelete != sqlschema.Restrict {
				t.Errorf("%s.%s: expected ON DELETE RESTRICT, got %s", table.Name, fk.Symbol, fk.OnDelete)
			}
		}
	}
	if count != 10 {
		t.Errorf("expected the 10 relationships in the booking design, got %d", count)
	}
}
