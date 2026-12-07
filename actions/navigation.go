package actions

import (
	"context"
	"fmt"

	"go.laravel.com/model"

	"app/models"
)

type NavItem struct {
	Key      string    `json:"key"`
	Title    string    `json:"title"`
	Icon     *string   `json:"icon"`
	Path     *string   `json:"path"`
	Children []NavItem `json:"children"`
}

// Navigation builds the sidebar for access: a menu shows when the user may
// view it, and a group shows when at least one of its children shows...
func Navigation(ctx context.Context, access models.Access) ([]NavItem, error) {
	menus, err := model.Query[models.Menu]().
		Scope(models.WithoutTrashed).
		WhereEq("is_active", true).
		OrderBy("sort_order").
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return nil, fmt.Errorf("load menus: %w", err)
	}

	models.LocalizeMenus(ctx, menus)

	return navItems(menus, nil, access), nil
}

func navItems(menus []models.Menu, parentID *int64, access models.Access) []NavItem {
	items := []NavItem{}
	for _, menu := range menus {
		if !sameParent(menu.ParentID, parentID) {
			continue
		}

		item := NavItem{Key: menu.Key, Title: menu.Title, Icon: menu.Icon, Path: menu.Path}
		item.Children = navItems(menus, &menu.ID, access)

		if menu.Path != nil && access.Can(menu.Key+".view") || len(item.Children) > 0 {
			items = append(items, item)
		}
	}

	return items
}

func sameParent(a, b *int64) bool {
	if a == nil || b == nil {
		return a == b
	}

	return *a == *b
}
