package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addStatusAndBlameColumnsToUsersTable(ctx context.Context) error {
	return schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.Boolean("is_active").Default(true)
		table.SoftDeletes()
		table.ForeignID("created_by").Nullable().References("users").NullOnDelete()
		table.ForeignID("updated_by").Nullable().References("users").NullOnDelete()
		table.ForeignID("deleted_by").Nullable().References("users").NullOnDelete()
	})
}
