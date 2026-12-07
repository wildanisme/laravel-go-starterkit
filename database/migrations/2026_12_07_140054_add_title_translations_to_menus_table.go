package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addTitleTranslationsToMenusTable(ctx context.Context) error {
	return schema.Alter(ctx, "menus", func(table *schema.Blueprint) {
		table.JSONB("title_translations").Default("{}")
	})
}
