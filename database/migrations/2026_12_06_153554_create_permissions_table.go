package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPermissionsTable(ctx context.Context) error {
	return schema.Create(ctx, "permissions", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("menu_id").Constrained().CascadeOnDelete()
		table.String("action")
		table.String("name").Unique()
		table.String("label")
		table.Timestamps()

		table.Unique("menu_id", "action")
	})
}
