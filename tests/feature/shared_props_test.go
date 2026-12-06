package feature_test

import (
	"testing"

	"app/database/factories"
	"app/tests"
)

func TestGuestsShareNoUser(t *testing.T) {
	client := tests.New(t)

	client.Get("/").AssertOK().AssertProp("auth.user", nil)
}

func TestSignedInUsersAreSharedWithoutSecrets(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Get("/").
		AssertOK().
		AssertProp("auth.user.email", user.Email).
		AssertPropMissing("auth.user.password").
		AssertPropMissing("auth.user.remember_token")
}

func TestGuestsShareNoPermissions(t *testing.T) {
	client := tests.New(t)

	client.Get("/").AssertOK().AssertProp("auth.permissions", []string{}).AssertProp("auth.isSuperAdmin", false)
}

func TestSignedInUsersShareTheirPermissions(t *testing.T) {
	client := tests.New(t)
	user := userWithPermissions(t, client, "users.view", "users.create")

	client.ActingAs(&user).Get("/").
		AssertOK().
		AssertProp("auth.permissions", []string{"users.create", "users.view"}).
		AssertProp("auth.isSuperAdmin", false)
}

func TestSuperAdminsAreFlagged(t *testing.T) {
	client := tests.New(t)
	user := superAdmin(t, client)

	client.ActingAs(&user).Get("/").AssertOK().AssertProp("auth.isSuperAdmin", true)
}

func TestGuestsShareNoNavigation(t *testing.T) {
	client := tests.New(t)
	client.Seed("menus")

	client.Get("/").AssertOK().AssertProp("navigation", []string{})
}

func TestSignedInUsersShareTheirNavigation(t *testing.T) {
	client := tests.New(t)
	client.Seed("menus")
	user := userWithPermissions(t, client, "dashboard.view")

	client.ActingAs(&user).Get("/administrator/dashboard").
		AssertOK().
		AssertProp("navigation.0.key", "dashboard").
		AssertProp("navigation.0.path", "/dashboard").
		AssertProp("adminPath", "/administrator").
		AssertPropMissing("navigation.1")
}
