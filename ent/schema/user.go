package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
)

type User struct{ ent.Schema }

func (User) Mixin() []ent.Mixin { return []ent.Mixin{BaseMixin{}} }

func (User) Fields() []ent.Field {
	return []ent.Field{
		field.String("full_name").SchemaType(map[string]string{dialect.Postgres: "varchar(150)"}).MaxLen(150),
		field.String("email").SchemaType(map[string]string{dialect.Postgres: "varchar(254)"}).MaxLen(254).Unique(),
		field.String("password_hash").Sensitive().SchemaType(map[string]string{dialect.Postgres: "varchar(255)"}).MaxLen(255),
		field.Enum("role").Values("USER", "ADMIN").SchemaType(map[string]string{dialect.Postgres: "user_role"}).Default("USER"),
	}
}

func (User) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("booking_series", BookingSeries.Type).StorageKey(edge.Symbol("booking_series_user_id_fkey")).Annotations(entsql.OnDelete(entsql.Restrict)),
		edge.To("bookings", Booking.Type).StorageKey(edge.Symbol("bookings_user_id_fkey")).Annotations(entsql.OnDelete(entsql.Restrict)),
		edge.To("booking_histories", BookingHistory.Type).StorageKey(edge.Symbol("booking_histories_actor_user_id_fkey")).Annotations(entsql.OnDelete(entsql.Restrict)),
		edge.To("notifications", Notification.Type).StorageKey(edge.Symbol("notifications_recipient_user_id_fkey")).Annotations(entsql.OnDelete(entsql.Restrict)),
	}
}

func (User) Annotations() []schema.Annotation {
	return []schema.Annotation{
		&entsql.Annotation{Table: "users"},
	}
}
