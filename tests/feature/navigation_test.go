package feature_test

import (
	"context"
	"slices"
	"testing"

	"go.laravel.com/db"

	"app/actions"
	"app/models"
	"app/tests"
)

func navigationFor(t *testing.T, client interface{ Context() context.Context }, user models.User) []actions.NavItem {
	t.Helper()

	access, err := models.LoadAccess(client.Context(), user.ID)
	if err != nil {
		t.Fatal(err)
	}
	items, err := actions.Navigation(client.Context(), access)
	if err != nil {
		t.Fatal(err)
	}

	return items
}

func keys(items []actions.NavItem) []string {
	var keys []string
	for _, item := range items {
		keys = append(keys, item.Key)
		for _, child := range item.Children {
			keys = append(keys, item.Key+">"+child.Key)
		}
	}

	return keys
}

func TestNavigationShowsOnlyViewableMenus(t *testing.T) {
	client := tests.New(t)
	client.Seed("menus")
	user := userWithPermissions(t, client, "dashboard.view", "roles.view")

	got := keys(navigationFor(t, client, user))
	want := []string{"dashboard", "access", "access>roles"}
	if !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestEmptyGroupsAreHidden(t *testing.T) {
	client := tests.New(t)
	client.Seed("menus")
	user := userWithPermissions(t, client, "dashboard.view")

	if got := keys(navigationFor(t, client, user)); !slices.Equal(got, []string{"dashboard"}) {
		t.Errorf("got %v", got)
	}
}

func TestInactiveMenusAreHidden(t *testing.T) {
	client := tests.New(t)
	client.Seed("menus")
	admin := superAdmin(t, client)

	if _, err := db.Table("menus").WhereEq("key", "audit-logs").Update(client.Context(), db.Values{"is_active": false}); err != nil {
		t.Fatal(err)
	}

	got := keys(navigationFor(t, client, admin))
	want := []string{"dashboard", "access", "access>users", "access>roles", "access>menus", "access>permissions", "website", "website>media", "website>public-menu", "settings", "settings>site-settings", "settings>languages", "settings>translations"}
	if !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}
