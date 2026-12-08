package schema_test

import (
	"testing"
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/field"
	"github.com/google/uuid"
	"user-management-go/ent/schema"
)

// Keep the inherited audit contract consistent as individual schemas evolve.
func TestEntitiesInheritAuditContract(t *testing.T) {
	entities := map[string]ent.Interface{
		"users": schema.User{}, "rooms": schema.Room{},
		"booking_series": schema.BookingSeries{}, "bookings": schema.Booking{},
		"booking_histories": schema.BookingHistory{}, "notifications": schema.Notification{},
	}
	required := []string{"id", "deleted_at", "created_at", "updated_at", "is_active", "created_by", "updated_by"}
	for name, entity := range entities {
		t.Run(name, func(t *testing.T) {
			fields := map[string]*field.Descriptor{}
			for _, mixin := range entity.Mixin() {
				for _, f := range mixin.Fields() {
					fields[f.Descriptor().Name] = f.Descriptor()
				}
			}
			for _, name := range required {
				if fields[name] == nil {
					t.Fatalf("missing inherited field %s", name)
				}
				if fields[name].Optional != (name == "deleted_at") {
					t.Errorf("unexpected nullability for %s", name)
				}
			}
			if !fields["deleted_at"].Nillable {
				t.Error("deleted_at must preserve NULL")
			}
			id := fields["id"].Default.(func() uuid.UUID)()
			if id == uuid.Nil || id.Version() != 4 {
				t.Errorf("expected UUID v4, got %s", id)
			}
			if fields["is_active"].Default != true {
				t.Error("is_active must default to true")
			}
			for _, name := range []string{"created_by", "updated_by"} {
				if fields[name].Default != "SYSTEM" {
					t.Errorf("%s must default to SYSTEM", name)
				}
			}
			before := time.Now()
			for _, name := range []string{"created_at", "updated_at"} {
				timestamp := fields[name].Default.(func() time.Time)()
				if timestamp.Before(before) || timestamp.After(time.Now()) {
					t.Errorf("%s default must be current time", name)
				}
			}
			updated := fields["updated_at"].UpdateDefault.(func() time.Time)()
			if updated.Before(before) || updated.After(time.Now()) {
				t.Error("updated_at must refresh on Ent updates")
			}
		})
	}
}
