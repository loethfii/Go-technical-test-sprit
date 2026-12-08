package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/mixin"
	"github.com/google/uuid"
	"time"
)

// BaseMixin supplies the shared identity and audit fields for every entity.
// It does not implement soft deletion or set the acting user automatically.
type BaseMixin struct{ mixin.Schema }

func (BaseMixin) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).Default(uuid.New).Annotations(entsql.DefaultExpr("uuid_generate_v4()")),
		field.Time("deleted_at").SchemaType(map[string]string{dialect.Postgres: "timestamptz"}).Optional().Nillable(),
		field.Time("created_at").SchemaType(map[string]string{dialect.Postgres: "timestamptz"}).Default(time.Now).Annotations(entsql.DefaultExpr("now()")),
		field.Time("updated_at").SchemaType(map[string]string{dialect.Postgres: "timestamptz"}).Default(time.Now).UpdateDefault(time.Now).Annotations(entsql.DefaultExpr("now()")),
		field.Bool("is_active").Default(true),
		field.String("created_by").SchemaType(map[string]string{dialect.Postgres: "varchar"}).Default("SYSTEM"),
		field.String("updated_by").SchemaType(map[string]string{dialect.Postgres: "varchar"}).Default("SYSTEM"),
	}
}
