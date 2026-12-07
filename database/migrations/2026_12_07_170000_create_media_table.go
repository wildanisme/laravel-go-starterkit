package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createMediaTable(ctx context.Context) error {
	return schema.Create(ctx, "media", func(table *schema.Blueprint) {
		table.ID()
		table.String("disk")
		table.Text("path")
		table.String("name")
		table.String("mime_type").Index()
		table.BigInteger("size")
		table.Integer("width").Nullable()
		table.Integer("height").Nullable()
		table.String("alt").Default("")
		table.JSONB("alt_translations").Default("{}")
		table.ForeignID("created_by").Nullable().References("users").NullOnDelete()
		table.ForeignID("updated_by").Nullable().References("users").NullOnDelete()
		table.Timestamps()
	})
}
