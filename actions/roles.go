package actions

import (
	"context"
	"fmt"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/audit"
	"app/models"
)

// SaveRole creates or updates the role and syncs its permissions in one
// transaction, auditing permission changes since join rows fire no events...
func SaveRole(ctx context.Context, role *models.Role, values db.Values, permissionIDs []int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if role.ID == 0 {
			role.Name, _ = values["name"].(string)
			role.Label, _ = values["label"].(string)
			if err := model.Create(ctx, role); err != nil {
				return fmt.Errorf("create role: %w", err)
			}
		} else if err := model.Update(ctx, role, values); err != nil {
			return fmt.Errorf("update role: %w", err)
		}

		changes, err := model.Sync(ctx, role, "permissions", permissionIDs)
		if err != nil {
			return fmt.Errorf("sync permissions: %w", err)
		}
		if len(changes.Attached) == 0 && len(changes.Detached) == 0 {
			return nil
		}

		return audit.Record(ctx, audit.Entry{
			Event: "permissions-synced",
			Type:  "roles",
			ID:    &role.ID,
			Old:   map[string]any{"detached_permission_ids": changes.Detached},
			New:   map[string]any{"attached_permission_ids": changes.Attached},
		})
	})
}
