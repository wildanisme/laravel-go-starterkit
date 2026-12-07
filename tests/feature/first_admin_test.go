package feature_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/models"
	"app/tests"
)

func assertSuperAdmin(t *testing.T, client *laraveltest.Client, email string) {
	t.Helper()

	user, err := model.Query[models.User]().WhereEq("email", email).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	access, err := models.LoadAccess(client.Context(), user.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !access.IsSuperAdmin() {
		t.Fatalf("%s is not a super-admin", email)
	}
}

func TestProductionNeverGetsTheDevelopmentAccounts(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"APP_ENV": "production"}))
	client.Seed("roles")
	client.Seed("users")

	client.AssertDatabaseMissing("users", db.Values{"email": "admin@example.com"})
	client.AssertDatabaseMissing("users", db.Values{"email": "test@example.com"})
}

func TestProductionSeedsTheFirstAdminFromTheEnvironment(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{
		"APP_ENV": "production", "ADMIN_EMAIL": "Owner@Example.com", "ADMIN_PASSWORD": "a-long-secret-phrase",
	}))
	client.Seed("roles")
	client.Seed("users")
	client.Seed("users")

	assertSuperAdmin(t, client, "owner@example.com")
	client.AssertDatabaseMissing("users", db.Values{"email": "admin@example.com"})
}

func TestAdminCreateMakesASuperAdmin(t *testing.T) {
	client := tests.New(t)
	client.Seed("roles")

	client.Command("admin:create",
		laraveltest.Answer("Name", "Owner"),
		laraveltest.Answer("Email address", "owner@example.com"),
		laraveltest.Answer("Password", "a-long-secret-phrase"),
	).AssertSuccessful()

	assertSuperAdmin(t, client, "owner@example.com")
}

func TestAdminCreateRunsUnattendedFromTheEnvironment(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{
		"ADMIN_EMAIL": "ops@example.com", "ADMIN_PASSWORD": "a-long-secret-phrase",
	}))
	client.Seed("roles")

	client.Command("admin:create -n").AssertSuccessful()
	assertSuperAdmin(t, client, "ops@example.com")

	client.Command("admin:create -n").AssertFailed().AssertErrorOutputContains("already exists")
}

func TestAdminCreateRefusesAShortPassword(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{
		"ADMIN_EMAIL": "ops@example.com", "ADMIN_PASSWORD": "short",
	}))
	client.Seed("roles")

	client.Command("admin:create -n").AssertFailed()
	client.AssertDatabaseMissing("users", db.Values{"email": "ops@example.com"})
}
