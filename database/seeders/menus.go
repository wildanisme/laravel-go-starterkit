package seeders

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/model"

	"app/actions"
	"app/i18n"
	"app/models"
)

type menuSeed struct {
	key      string
	title    string
	titles   i18n.Translations
	icon     string
	path     string
	actions  []string
	children []menuSeed
}

var crud = []string{"view", "create", "update", "delete"}

var trashable = []string{"view", "create", "update", "soft-delete", "restore", "delete"}

var defaultMenus = []menuSeed{
	{key: "dashboard", title: "Dashboard", titles: i18n.Translations{"id": "Dasbor"}, icon: "LayoutDashboard", path: "/dashboard", actions: []string{"view"}},
	{key: "access", title: "Access Control", titles: i18n.Translations{"id": "Kontrol Akses"}, icon: "ShieldCheck", children: []menuSeed{
		{key: "users", title: "Users", titles: i18n.Translations{"id": "Pengguna"}, icon: "Users", path: "/users", actions: trashable},
		{key: "roles", title: "Roles", titles: i18n.Translations{"id": "Peran"}, icon: "KeyRound", path: "/roles", actions: crud},
		{key: "menus", title: "Menus", titles: i18n.Translations{"id": "Menu"}, icon: "ListTree", path: "/menus", actions: trashable},
		{key: "permissions", title: "Permissions", titles: i18n.Translations{"id": "Izin"}, icon: "Lock", path: "/permissions", actions: crud},
	}},
	{key: "website", title: "Website", titles: i18n.Translations{"id": "Situs web"}, icon: "Monitor", children: []menuSeed{
		{key: "media", title: "Media", titles: i18n.Translations{"id": "Media"}, icon: "Image", path: "/media", actions: []string{"view", "upload", "update", "delete"}},
		{key: "public-menu", title: "Public menu", titles: i18n.Translations{"id": "Menu publik"}, icon: "PanelTop", path: "/public-menu", actions: crud},
	}},
	{key: "settings", title: "Settings", titles: i18n.Translations{"id": "Pengaturan"}, icon: "Settings", children: []menuSeed{
		// Each site settings section has its own permission to change it;
		// view shows them all, read-only where that permission is missing.
		{key: "site-settings", title: "Site settings", titles: i18n.Translations{"id": "Pengaturan situs"}, icon: "Wrench", path: "/site-settings",
			actions: []string{"view", "general", "identity", "social", "storage"}},
		{key: "languages", title: "Languages", titles: i18n.Translations{"id": "Bahasa"}, icon: "Languages", path: "/languages", actions: crud},
		{key: "translations", title: "Translations", titles: i18n.Translations{"id": "Terjemahan"}, icon: "Globe", path: "/translations", actions: []string{"view", "update"}},
	}},
	{key: "audit-logs", title: "Audit Logs", titles: i18n.Translations{"id": "Log Audit"}, icon: "History", path: "/audit-logs", actions: []string{"view"}},
}

func menus(ctx context.Context) error {
	return seedMenus(event.Muted(ctx), nil, defaultMenus)
}

func seedMenus(ctx context.Context, parentID *int64, seeds []menuSeed) error {
	for i, seed := range seeds {
		titles := db.JSON[i18n.Translations]{V: seed.titles}
		values := db.Values{"title": seed.title, "title_translations": titles, "icon": seed.icon, "parent_id": parentID, "sort_order": (i + 1) * 10}
		if seed.path != "" {
			values["path"] = seed.path
		}

		menu, _, err := model.FirstOrCreate[models.Menu](ctx, db.Values{"key": seed.key}, values)
		if err != nil {
			return err
		}

		// Menus seeded before titles were translated get them, unless an
		// admin has renamed or translated the menu since.
		if menu.Title == seed.title && len(menu.TitleTranslations.V) == 0 && len(seed.titles) > 0 {
			if err := model.Update(ctx, &menu, db.Values{"title_translations": titles}); err != nil {
				return err
			}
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
