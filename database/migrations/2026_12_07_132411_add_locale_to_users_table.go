package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addLocaleToUsersTable(ctx context.Context) error {
	return schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.String("locale").Nullable()
	})
}
