package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createAuditLogsTable(ctx context.Context) error {
	return schema.Create(ctx, "audit_logs", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Nullable().References("users").NullOnDelete()
		table.String("event")
		table.String("auditable_type").Nullable()
		table.BigInteger("auditable_id").Nullable()
		table.JSONB("old_values").Nullable()
		table.JSONB("new_values").Nullable()
		table.String("ip_address").Length(45).Nullable()
		table.Text("user_agent").Nullable()
		table.Timestamp("created_at").UseCurrent()

		table.Index("auditable_type", "auditable_id")
		table.Index("user_id")
		table.Index("created_at")
	})
}
