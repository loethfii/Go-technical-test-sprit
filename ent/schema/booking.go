package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/google/uuid"
)

type Booking struct{ ent.Schema }

func (Booking) Mixin() []ent.Mixin { return []ent.Mixin{BaseMixin{}} }

func (Booking) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("room_id", uuid.UUID{}),
		field.UUID("user_id", uuid.UUID{}),
		field.UUID("series_id", uuid.UUID{}).Optional().Nillable(),
		field.Time("original_starts_at").SchemaType(map[string]string{dialect.Postgres: "timestamptz"}).Optional().Nillable(),
		field.String("title").SchemaType(map[string]string{dialect.Postgres: "varchar(200)"}).MaxLen(200),
		field.Text("description").Optional().Nillable(),
		field.Time("starts_at").SchemaType(map[string]string{dialect.Postgres: "timestamptz"}),
		field.Time("ends_at").SchemaType(map[string]string{dialect.Postgres: "timestamptz"}),
		field.Enum("status").Values("CONFIRMED", "CHECKED_IN", "COMPLETED", "CANCELLED", "RELEASED").SchemaType(map[string]string{dialect.Postgres: "booking_status"}).Default("CONFIRMED"),
		field.Time("check_in_deadline_at").SchemaType(map[string]string{dialect.Postgres: "timestamptz"}),
		field.Time("checked_in_at").SchemaType(map[string]string{dialect.Postgres: "timestamptz"}).Optional().Nillable(),
		field.Time("cancelled_at").SchemaType(map[string]string{dialect.Postgres: "timestamptz"}).Optional().Nillable(),
		field.Text("cancellation_reason").Optional().Nillable(),
		field.Time("released_at").SchemaType(map[string]string{dialect.Postgres: "timestamptz"}).Optional().Nillable(),
	}
}

func (Booking) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("room", Room.Type).Ref("bookings").Field("room_id").Unique().Required(),
		edge.From("user", User.Type).Ref("bookings").Field("user_id").Unique().Required(),
		edge.From("series", BookingSeries.Type).Ref("bookings").Field("series_id").Unique(),
		edge.To("histories", BookingHistory.Type).StorageKey(edge.Symbol("booking_histories_booking_id_fkey")).Annotations(entsql.OnDelete(entsql.Restrict)),
		edge.To("notifications", Notification.Type).StorageKey(edge.Symbol("notifications_booking_id_fkey")).Annotations(entsql.OnDelete(entsql.Restrict)),
	}
}

func (Booking) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("room_id", "starts_at").StorageKey("bookings_room_id_starts_at_idx"),
		index.Fields("user_id", "starts_at").StorageKey("bookings_user_id_starts_at_idx"),
		index.Fields("status", "check_in_deadline_at").StorageKey("bookings_status_check_in_deadline_at_idx"),
		index.Fields("series_id", "original_starts_at").Unique().StorageKey("bookings_unique_occurrence"),
	}
}

func (Booking) Annotations() []schema.Annotation {
	return []schema.Annotation{
		&entsql.Annotation{Table: "bookings",
			Checks: map[string]string{"bookings_valid_interval": "ends_at > starts_at", "bookings_valid_check_in_deadline": "check_in_deadline_at >= starts_at AND check_in_deadline_at < ends_at", "bookings_valid_occurrence": "(series_id IS NULL AND original_starts_at IS NULL) OR (series_id IS NOT NULL AND original_starts_at IS NOT NULL)"},
		},
	}
}
