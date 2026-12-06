package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addImpersonatorIdToAuditLogsTable(ctx context.Context) error {
	return schema.Alter(ctx, "audit_logs", func(table *schema.Blueprint) {
		table.ForeignID("impersonator_id").Nullable().References("users").NullOnDelete()
		table.Index("impersonator_id")
	})
}
