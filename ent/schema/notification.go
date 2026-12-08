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

type Notification struct{ ent.Schema }

func (Notification) Mixin() []ent.Mixin { return []ent.Mixin{BaseMixin{}} }

func (Notification) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("booking_id", uuid.UUID{}),
		field.UUID("booking_history_id", uuid.UUID{}),
		field.UUID("recipient_user_id", uuid.UUID{}),
		field.Enum("type").Values("BOOKING_CREATED", "BOOKING_UPDATED", "BOOKING_CANCELLED", "BOOKING_REMINDER", "BOOKING_RELEASED").SchemaType(map[string]string{dialect.Postgres: "notification_type"}),
		field.String("channel").SchemaType(map[string]string{dialect.Postgres: "varchar(20)"}).MaxLen(20).Default("EMAIL"),
		field.String("recipient_address").SchemaType(map[string]string{dialect.Postgres: "varchar(254)"}).MaxLen(254),
		field.JSON("payload", map[string]any{}).SchemaType(map[string]string{dialect.Postgres: "jsonb"}),
		field.Enum("status").Values("PENDING", "PROCESSING", "SENT", "FAILED", "CANCELLED").SchemaType(map[string]string{dialect.Postgres: "notification_status"}).Default("PENDING"),
		field.Time("scheduled_at").SchemaType(map[string]string{dialect.Postgres: "timestamptz"}),
		field.Time("sent_at").SchemaType(map[string]string{dialect.Postgres: "timestamptz"}).Optional().Nillable(),
		field.Int("attempts").SchemaType(map[string]string{dialect.Postgres: "integer"}).Default(0),
		field.Time("locked_until").SchemaType(map[string]string{dialect.Postgres: "timestamptz"}).Optional().Nillable(),
		field.Text("last_error").Optional().Nillable(),
		field.String("deduplication_key").SchemaType(map[string]string{dialect.Postgres: "varchar(255)"}).MaxLen(255).Unique(),
	}
}

func (Notification) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("booking", Booking.Type).Ref("notifications").Field("booking_id").Unique().Required(),
		edge.From("history", BookingHistory.Type).Ref("notifications").Field("booking_history_id").Unique().Required(),
		edge.From("recipient", User.Type).Ref("notifications").Field("recipient_user_id").Unique().Required(),
	}
}

func (Notification) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("status", "scheduled_at").StorageKey("notifications_status_scheduled_at_idx"),
		index.Fields("booking_id").StorageKey("notifications_booking_id_idx"),
		index.Fields("booking_history_id").StorageKey("notifications_booking_history_id_idx"),
		index.Fields("recipient_user_id").StorageKey("notifications_recipient_user_id_idx"),
	}
}

func (Notification) Annotations() []schema.Annotation {
	return []schema.Annotation{
		&entsql.Annotation{Table: "notifications",
			Checks: map[string]string{"notifications_nonnegative_attempts": "attempts >= 0"},
		},
	}
}
