package feature_test

import (
	"testing"

	"app/tests"
)

func TestMissingPagesRenderTheErrorPage(t *testing.T) {
	client := tests.New(t)

	client.Get("/administrator/does-not-exist").
		AssertNotFound().
		AssertInertia("Error").
		AssertProp("error.status", 404)
}

func TestMissingPublicPagesKeepTheSitesLayout(t *testing.T) {
	client := withLanguages(t)

	client.Get("/does-not-exist").
		AssertNotFound().
		AssertInertia("public/NotFound").
		AssertSee(`name="robots" content="noindex"`).
		AssertSee("Halaman tidak ditemukan")
	client.Get("/en/does-not-exist").AssertNotFound().AssertSee("Page not found · Laravel")
}

func TestForbiddenPagesRenderTheErrorPage(t *testing.T) {
	client := tests.New(t)
	user := userWithPermissions(t, client, "dashboard.view")

	client.ActingAs(&user).Get("/administrator/users").
		AssertForbidden().
		AssertInertia("Error").
		AssertProp("error.status", 403)
}
