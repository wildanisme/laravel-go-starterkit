package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createLanguagesTable(ctx context.Context) error {
	return schema.Create(ctx, "languages", func(table *schema.Blueprint) {
		table.ID()
		table.String("code").Unique()
		table.String("name")
		table.Boolean("is_default").Default(false)
		table.Boolean("is_active").Default(true)
		table.Integer("sort_order").Default(0)
		table.ForeignID("created_by").Nullable().References("users").NullOnDelete()
		table.ForeignID("updated_by").Nullable().References("users").NullOnDelete()
		table.Timestamps()
	})
}
