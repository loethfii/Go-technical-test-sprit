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

type BookingSeries struct{ ent.Schema }

func (BookingSeries) Mixin() []ent.Mixin { return []ent.Mixin{BaseMixin{}} }

func (BookingSeries) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("room_id", uuid.UUID{}),
		field.UUID("user_id", uuid.UUID{}),
		field.String("title").SchemaType(map[string]string{dialect.Postgres: "varchar(200)"}).MaxLen(200),
		field.Text("description").Optional().Nillable(),
		field.String("timezone").SchemaType(map[string]string{dialect.Postgres: "varchar(100)"}).MaxLen(100).Default("Asia/Jakarta"),
		field.Time("starts_at").SchemaType(map[string]string{dialect.Postgres: "timestamptz"}),
		field.Int("duration_minutes").SchemaType(map[string]string{dialect.Postgres: "integer"}),
		field.Text("recurrence_rule"),
	}
}

func (BookingSeries) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("room", Room.Type).Ref("booking_series").Field("room_id").Unique().Required(),
		edge.From("user", User.Type).Ref("booking_series").Field("user_id").Unique().Required(),
		edge.To("bookings", Booking.Type).StorageKey(edge.Symbol("bookings_series_id_fkey")).Annotations(entsql.OnDelete(entsql.Restrict)),
	}
}

func (BookingSeries) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("user_id").StorageKey("booking_series_user_id_idx"),
		index.Fields("room_id").StorageKey("booking_series_room_id_idx"),
	}
}

func (BookingSeries) Annotations() []schema.Annotation {
	return []schema.Annotation{
		&entsql.Annotation{Table: "booking_series",
			Checks: map[string]string{"series_positive_duration": "duration_minutes > 0"},
		},
	}
}
