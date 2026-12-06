package feature_test

import (
	"testing"

	"app/tests"
)

func TestTheAdminRootRedirectsToTheDashboard(t *testing.T) {
	client := tests.New(t)

	client.WithoutRedirects().Get("/administrator").AssertRedirect("/administrator/dashboard")
}

func TestAdminPagesAreOnlyServedUnderThePrefix(t *testing.T) {
	client := tests.New(t)

	client.Get("/login").AssertNotFound()
	client.Get("/users").AssertNotFound()
	client.Get("/administrator/login").AssertOK().AssertInertia("auth/Login")
}
