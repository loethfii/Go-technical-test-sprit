package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
)

type Room struct{ ent.Schema }

func (Room) Mixin() []ent.Mixin { return []ent.Mixin{BaseMixin{}} }

func (Room) Fields() []ent.Field {
	return []ent.Field{
		field.String("code").SchemaType(map[string]string{dialect.Postgres: "varchar(50)"}).MaxLen(50).Unique(),
		field.String("name").SchemaType(map[string]string{dialect.Postgres: "varchar(150)"}).MaxLen(150),
		field.String("location").SchemaType(map[string]string{dialect.Postgres: "varchar(255)"}).MaxLen(255),
		field.Int("capacity").SchemaType(map[string]string{dialect.Postgres: "integer"}),
		field.Text("description").Optional().Nillable(),
	}
}

func (Room) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("booking_series", BookingSeries.Type).StorageKey(edge.Symbol("booking_series_room_id_fkey")).Annotations(entsql.OnDelete(entsql.Restrict)),
		edge.To("bookings", Booking.Type).StorageKey(edge.Symbol("bookings_room_id_fkey")).Annotations(entsql.OnDelete(entsql.Restrict)),
	}
}

func (Room) Annotations() []schema.Annotation {
	return []schema.Annotation{
		&entsql.Annotation{Table: "rooms",
			Checks: map[string]string{"rooms_positive_capacity": "capacity > 0"},
		},
	}
}
