package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// createTranslationsTable stores the translations admins edit. Each row
// overrides one English source text, in one group, for one language;
// text without a row falls back to the dictionaries in resources/lang.
func createTranslationsTable(ctx context.Context) error {
	return schema.Create(ctx, "translations", func(table *schema.Blueprint) {
		table.ID()
		table.String("locale")
		table.String("group_name")
		table.Text("source")
		table.Text("value")
		table.ForeignID("created_by").Nullable().References("users").NullOnDelete()
		table.ForeignID("updated_by").Nullable().References("users").NullOnDelete()
		table.Timestamps()
		table.Unique("locale", "group_name", "source")
	})
}
