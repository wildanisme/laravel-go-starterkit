package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createRolesTable(ctx context.Context) error {
	return schema.Create(ctx, "roles", func(table *schema.Blueprint) {
		table.ID()
		table.String("name").Unique()
		table.String("label")
		table.ForeignID("created_by").Nullable().References("users").NullOnDelete()
		table.ForeignID("updated_by").Nullable().References("users").NullOnDelete()
		table.Timestamps()
	})
}
