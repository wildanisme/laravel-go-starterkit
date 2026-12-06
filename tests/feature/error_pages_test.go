package feature_test

import (
	"testing"

	"app/tests"
)

func TestMissingPagesRenderTheErrorPage(t *testing.T) {
	client := tests.New(t)

	client.Get("/does-not-exist").
		AssertNotFound().
		AssertInertia("Error").
		AssertProp("error.status", 404)
}

func TestForbiddenPagesRenderTheErrorPage(t *testing.T) {
	client := tests.New(t)
	user := userWithPermissions(t, client, "dashboard.view")

	client.ActingAs(&user).Get("/administrator/users").
		AssertForbidden().
		AssertInertia("Error").
		AssertProp("error.status", 403)
}
