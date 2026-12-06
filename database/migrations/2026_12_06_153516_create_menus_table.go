package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createMenusTable(ctx context.Context) error {
	return schema.Create(ctx, "menus", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("parent_id").Nullable().References("menus").CascadeOnDelete()
		table.String("key").Unique()
		table.String("title")
		table.String("icon").Nullable()
		table.String("path").Nullable()
		table.Integer("sort_order").Default(0)
		table.Boolean("is_active").Default(true)
		table.ForeignID("created_by").Nullable().References("users").NullOnDelete()
		table.ForeignID("updated_by").Nullable().References("users").NullOnDelete()
		table.ForeignID("deleted_by").Nullable().References("users").NullOnDelete()
		table.Timestamps()
		table.SoftDeletes()

		table.Index("parent_id", "sort_order")
	})
}
