package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createSettingsTable(ctx context.Context) error {
	return schema.Create(ctx, "settings", func(table *schema.Blueprint) {
		table.ID()
		table.String("section").Unique()
		table.JSONB("values").Default("{}")
		table.ForeignID("created_by").Nullable().References("users").NullOnDelete()
		table.ForeignID("updated_by").Nullable().References("users").NullOnDelete()
		table.Timestamps()
	})
}
