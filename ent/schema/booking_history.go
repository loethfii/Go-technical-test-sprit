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

type BookingHistory struct{ ent.Schema }

func (BookingHistory) Mixin() []ent.Mixin { return []ent.Mixin{BaseMixin{}} }

func (BookingHistory) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("booking_id", uuid.UUID{}),
		field.UUID("actor_user_id", uuid.UUID{}).Optional().Nillable(),
		field.Enum("event_type").Values("CREATED", "UPDATED", "CANCELLED", "CHECKED_IN", "COMPLETED", "AUTO_RELEASED").SchemaType(map[string]string{dialect.Postgres: "booking_event_type"}),
		field.JSON("before_data", map[string]any{}).SchemaType(map[string]string{dialect.Postgres: "jsonb"}).Optional(),
		field.JSON("after_data", map[string]any{}).SchemaType(map[string]string{dialect.Postgres: "jsonb"}),
		field.Text("reason").Optional().Nillable(),
	}
}

func (BookingHistory) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("booking", Booking.Type).Ref("histories").Field("booking_id").Unique().Required(),
		edge.From("actor", User.Type).Ref("booking_histories").Field("actor_user_id").Unique(),
		edge.To("notifications", Notification.Type).StorageKey(edge.Symbol("notifications_booking_history_id_fkey")).Annotations(entsql.OnDelete(entsql.Restrict)),
	}
}

func (BookingHistory) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("booking_id", "created_at").StorageKey("booking_histories_booking_id_created_at_idx"),
	}
}

func (BookingHistory) Annotations() []schema.Annotation {
	return []schema.Annotation{
		&entsql.Annotation{Table: "booking_histories"},
	}
}
