package seeders

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/model"

	"app/actions"
	"app/models"
)

type menuSeed struct {
	key      string
	title    string
	icon     string
	path     string
	actions  []string
	children []menuSeed
}

var crud = []string{"view", "create", "update", "delete"}

var trashable = []string{"view", "create", "update", "soft-delete", "restore", "delete"}

var defaultMenus = []menuSeed{
	{key: "dashboard", title: "Dashboard", icon: "LayoutDashboard", path: "/dashboard", actions: []string{"view"}},
	{key: "access", title: "Access Control", icon: "ShieldCheck", children: []menuSeed{
		{key: "users", title: "Users", icon: "Users", path: "/users", actions: trashable},
		{key: "roles", title: "Roles", icon: "KeyRound", path: "/roles", actions: crud},
		{key: "menus", title: "Menus", icon: "ListTree", path: "/menus", actions: trashable},
		{key: "permissions", title: "Permissions", icon: "Lock", path: "/permissions", actions: crud},
	}},
	{key: "audit-logs", title: "Audit Logs", icon: "History", path: "/audit-logs", actions: []string{"view"}},
}

func menus(ctx context.Context) error {
	return seedMenus(event.Muted(ctx), nil, defaultMenus)
}

func seedMenus(ctx context.Context, parentID *int64, seeds []menuSeed) error {
	for i, seed := range seeds {
		values := db.Values{"title": seed.title, "icon": seed.icon, "parent_id": parentID, "sort_order": (i + 1) * 10}
		if seed.path != "" {
			values["path"] = seed.path
		}

		menu, _, err := model.FirstOrCreate[models.Menu](ctx, db.Values{"key": seed.key}, values)
		if err != nil {
			return err
		}

		if len(seed.actions) > 0 {
			if err := actions.EnsureMenuPermissions(ctx, &menu, seed.actions); err != nil {
				return err
			}
		}

		if err := seedMenus(ctx, &menu.ID, seed.children); err != nil {
			return err
		}
	}

	return nil
}
