package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPublicMenuItemsTable(ctx context.Context) error {
	return schema.Create(ctx, "public_menu_items", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("parent_id").Nullable().References("public_menu_items").CascadeOnDelete()
		table.String("label")
		table.JSONB("label_translations").Default("{}")
		table.String("url")
		table.Integer("sort_order").Default(0)
		table.Boolean("is_active").Default(true)
		table.ForeignID("created_by").Nullable().References("users").NullOnDelete()
		table.ForeignID("updated_by").Nullable().References("users").NullOnDelete()
		table.Timestamps()
	})
}
