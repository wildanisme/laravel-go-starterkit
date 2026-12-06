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

// EnsureMenuPermissions creates the permissions the menu lacks and keeps the
// ones it already has, so seeders never remove actions added later...
func EnsureMenuPermissions(ctx context.Context, menu *models.Menu, actions []string) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		existing, err := model.Related[models.Permission](menu, "permissions").Pluck[string](ctx, "action")
		if err != nil {
			return fmt.Errorf("load menu permissions: %w", err)
		}

		for _, action := range actions {
			if slices.Contains(existing, action) {
				continue
			}
			if _, err := CreatePermission(ctx, menu, action, ActionLabel(action)); err != nil {
				return err
			}
		}

		return nil
	})
}

func CreatePermission(ctx context.Context, menu *models.Menu, action, label string) (models.Permission, error) {
	permission := models.Permission{
		MenuID: menu.ID,
		Action: action,
		Name:   menu.Key + "." + action,
		Label:  label,
	}
	if err := model.Create(ctx, &permission); err != nil {
		return permission, fmt.Errorf("create permission %s: %w", permission.Name, err)
	}

	return permission, nil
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
