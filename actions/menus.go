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

// SaveMenu creates or updates the menu and makes its permissions match
// actions in one transaction...
func SaveMenu(ctx context.Context, menu *models.Menu, values db.Values, actions []string) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if menu.ID == 0 {
			if err := model.Create(ctx, menu); err != nil {
				return fmt.Errorf("create menu: %w", err)
			}
		} else if err := model.Update(ctx, menu, values); err != nil {
			return fmt.Errorf("update menu: %w", err)
		}

		return SyncMenuPermissions(ctx, menu, actions)
	})
}

// MoveMenu swaps the menu with its previous or next sibling, renumbering the
// siblings first so menus that share a sort order still move...
func MoveMenu(ctx context.Context, menu *models.Menu, offset int) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		query := model.Query[models.Menu]().Scope(models.WithoutTrashed)
		if menu.ParentID == nil {
			query = query.WhereNull("parent_id")
		} else {
			query = query.WhereEq("parent_id", *menu.ParentID)
		}
		siblings, err := query.OrderBy("sort_order").OrderBy("id").Get(ctx)
		if err != nil {
			return fmt.Errorf("load sibling menus: %w", err)
		}

		from := slices.IndexFunc(siblings, func(m models.Menu) bool { return m.ID == menu.ID })
		to := from + offset
		if from < 0 || to < 0 || to >= len(siblings) {
			return nil
		}
		siblings[from], siblings[to] = siblings[to], siblings[from]

		for i, sibling := range siblings {
			order := int64((i + 1) * 10)
			if sibling.SortOrder == order {
				continue
			}
			if err := model.Update(ctx, &sibling, db.Values{"sort_order": order}); err != nil {
				return fmt.Errorf("reorder menu %s: %w", sibling.Key, err)
			}
		}

		return nil
	})
}
