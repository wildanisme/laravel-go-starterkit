package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func logIn(client *laraveltest.Client, user models.User) {
	client.Post("/administrator/login", url.Values{"email": {user.Email}, "password": {"password"}})
}

func TestSuperAdminsCanImpersonateAUser(t *testing.T) {
	client := tests.New(t)
	admin := superAdmin(t, client)
	target := client.Create(factories.User)
	logIn(client, admin)

	client.Post(fmt.Sprintf("/administrator/users/%d/impersonation", target.ID), nil).
		AssertRedirect("/administrator/dashboard").
		AssertAuthenticatedAs(&target)

	client.Get("/administrator/dashboard").
		AssertProp("auth.user.id", float64(target.ID)).
		AssertProp("auth.impersonator.id", float64(admin.ID))
	client.AssertDatabaseHas("audit_logs", db.Values{"event": "impersonation-started", "user_id": admin.ID, "auditable_id": target.ID})
}

func TestStoppingReturnsTheSuperAdminToTheirOwnAccount(t *testing.T) {
	client := tests.New(t)
	admin := superAdmin(t, client)
	target := client.Create(factories.User)
	logIn(client, admin)
	client.Post(fmt.Sprintf("/administrator/users/%d/impersonation", target.ID), nil)

	client.Delete("/administrator/impersonation").
		AssertRedirect("/administrator/users").
		AssertAuthenticatedAs(&admin)

	client.Get("/administrator/dashboard").AssertProp("auth.impersonator", nil)
	client.AssertDatabaseHas("audit_logs", db.Values{"event": "impersonation-ended", "user_id": admin.ID, "auditable_id": target.ID})
}

func TestOnlySuperAdminsCanImpersonate(t *testing.T) {
	client := tests.New(t)
	manager := userWithPermissions(t, client, "users.view", "users.update")
	target := client.Create(factories.User)
	logIn(client, manager)

	client.Post(fmt.Sprintf("/administrator/users/%d/impersonation", target.ID), nil).AssertForbidden()
	client.AssertDatabaseMissing("audit_logs", db.Values{"event": "impersonation-started"})
}

func TestSuperAdminsCannotImpersonateThemselvesOrOtherSuperAdmins(t *testing.T) {
	client := tests.New(t)
	admin := superAdmin(t, client)
	other := superAdmin(t, client)
	logIn(client, admin)

	client.Post(fmt.Sprintf("/administrator/users/%d/impersonation", admin.ID), nil).AssertForbidden()
	client.Post(fmt.Sprintf("/administrator/users/%d/impersonation", other.ID), nil).AssertForbidden()
}

func TestInactiveAndTrashedUsersCannotBeImpersonated(t *testing.T) {
	client := tests.New(t)
	admin := superAdmin(t, client)
	inactive := client.Create(factories.User, func(u *models.User) { u.IsActive = new(false) })
	trashed := client.Create(factories.User)
	logIn(client, admin)
	client.Delete(fmt.Sprintf("/administrator/users/%d", trashed.ID))

	client.Post(fmt.Sprintf("/administrator/users/%d/impersonation", inactive.ID), nil).AssertForbidden()
	client.Post(fmt.Sprintf("/administrator/users/%d/impersonation", trashed.ID), nil).AssertNotFound()
}

func TestStoppingWithoutImpersonatingIsForbidden(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	logIn(client, user)

	client.Delete("/administrator/impersonation").AssertForbidden()
}

func TestChangesMadeWhileImpersonatingNameTheSuperAdmin(t *testing.T) {
	client := tests.New(t)
	client.Seed("menus")
	admin := superAdmin(t, client)
	target := userWithPermissions(t, client, "users.view", "users.soft-delete")
	victim := client.Create(factories.User)
	logIn(client, admin)
	client.Post(fmt.Sprintf("/administrator/users/%d/impersonation", target.ID), nil)

	client.Delete(fmt.Sprintf("/administrator/users/%d", victim.ID))

	client.AssertDatabaseHas("audit_logs", db.Values{
		"event": "trashed", "auditable_id": victim.ID, "user_id": target.ID, "impersonator_id": admin.ID,
	})
	client.AssertDatabaseHas("audit_logs", db.Values{"event": "impersonation-started", "impersonator_id": nil})
}

func impersonating(t *testing.T, client *laraveltest.Client) (admin, target models.User) {
	t.Helper()
	admin = superAdmin(t, client)
	target = client.Create(factories.User)
	logIn(client, admin)
	client.Post(fmt.Sprintf("/administrator/users/%d/impersonation", target.ID), nil).AssertAuthenticatedAs(&target)

	return admin, target
}

func TestAccountOwnerActionsAreBlockedWhileImpersonating(t *testing.T) {
	client := tests.New(t)
	_, target := impersonating(t, client)

	client.Put("/administrator/profile/password", url.Values{
		"current_password": {"password"}, "password": {"new-password-123"}, "password_confirmation": {"new-password-123"},
	}).AssertForbidden()
	client.Post("/administrator/profile/other-sessions", url.Values{"_method": {"DELETE"}, "password": {"password"}}).AssertForbidden()
	client.Post("/administrator/profile", url.Values{"_method": {"DELETE"}, "password": {"password"}}).AssertForbidden()

	client.AssertDatabaseHas("users", db.Values{"id": target.ID, "deleted_at": nil})
}

func TestLoggingOutWhileImpersonatingLogsOutTheSuperAdmin(t *testing.T) {
	client := tests.New(t)
	admin, target := impersonating(t, client)

	client.Delete("/administrator/logout").AssertRedirect("/administrator/login").AssertGuest()

	client.AssertDatabaseHas("audit_logs", db.Values{"event": "impersonation-ended", "user_id": admin.ID, "auditable_id": target.ID})
	client.AssertDatabaseHas("audit_logs", db.Values{"event": "logout", "user_id": admin.ID})
	client.AssertDatabaseMissing("audit_logs", db.Values{"event": "logout", "user_id": target.ID})
}
