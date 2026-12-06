package actions

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// SyncMenuPermissions makes the menu's permissions match actions exactly,
// creating "<key>.<action>" for each new action and deleting the rest...
func SyncMenuPermissions(ctx context.Context, menu *models.Menu, actions []string) error {
	return syncMenuPermissions(ctx, menu, actions, true)
}

// EnsureMenuPermissions creates the permissions the menu lacks and keeps the
// ones it already has, so seeders never remove actions added later...
func EnsureMenuPermissions(ctx context.Context, menu *models.Menu, actions []string) error {
	return syncMenuPermissions(ctx, menu, actions, false)
}

func syncMenuPermissions(ctx context.Context, menu *models.Menu, actions []string, prune bool) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		existing, err := model.Related[models.Permission](menu, "permissions").Get(ctx)
		if err != nil {
			return fmt.Errorf("load menu permissions: %w", err)
		}

		for _, permission := range existing {
			if !prune || slices.Contains(actions, permission.Action) {
				continue
			}
			if err := model.Delete(ctx, &permission); err != nil {
				return fmt.Errorf("delete permission %s: %w", permission.Name, err)
			}
		}

		for _, action := range actions {
			if slices.ContainsFunc(existing, func(p models.Permission) bool { return p.Action == action }) {
				continue
			}
			permission := models.Permission{
				MenuID: menu.ID,
				Action: action,
				Name:   menu.Key + "." + action,
				Label:  ActionLabel(action),
			}
			if err := model.Create(ctx, &permission); err != nil {
				return fmt.Errorf("create permission %s: %w", permission.Name, err)
			}
		}

		return nil
	})
}

func ActionLabel(action string) string {
	words := strings.Split(action, "-")
	for i, word := range words {
		if word != "" {
			words[i] = strings.ToUpper(word[:1]) + word[1:]
		}
	}

	return strings.Join(words, " ")
}
