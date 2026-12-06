package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createRolePivotTables(ctx context.Context) error {
	err := schema.Create(ctx, "permission_role", func(table *schema.Blueprint) {
		table.ForeignID("permission_id").Constrained().CascadeOnDelete()
		table.ForeignID("role_id").Constrained().CascadeOnDelete()

		table.Unique("permission_id", "role_id")
		table.Index("role_id")
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "role_user", func(table *schema.Blueprint) {
		table.ForeignID("role_id").Constrained().CascadeOnDelete()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()

		table.Unique("role_id", "user_id")
		table.Index("user_id")
	})
}
