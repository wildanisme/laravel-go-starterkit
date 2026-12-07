package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestGuestsCannotSeeTheProfile(t *testing.T) {
	client := tests.New(t)

	client.Get("/administrator/profile").AssertRedirect("/administrator/login")
}

func TestUsersCanSeeTheirProfile(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Get("/administrator/profile").AssertOK().AssertInertia("profile/Edit")
}

func TestUsersCanUpdateTheirProfile(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).From("/administrator/profile").
		Put("/administrator/profile", url.Values{"name": {"New Name"}, "email": {"New@Example.com"}, "current_password": {"password"}}).
		AssertRedirectBack()

	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "name": "New Name", "email": "new@example.com"})
}

func TestChangingTheEmailTakesTheCurrentPassword(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Put("/administrator/profile", url.Values{"name": {user.Name}, "email": {"taken-over@example.com"}}).
		AssertInvalid("current_password")
	client.ActingAs(&user).Put("/administrator/profile", url.Values{
		"name": {user.Name}, "email": {"taken-over@example.com"}, "current_password": {"wrong-password"},
	}).AssertInvalid("current_password")

	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "email": user.Email})
}

func TestChangingOnlyTheNameNeedsNoPassword(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).From("/administrator/profile").
		Put("/administrator/profile", url.Values{"name": {"Just A Name"}, "email": {user.Email}}).
		AssertRedirectBack()

	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "name": "Just A Name"})
}

func TestProfileEmailsMustBeUnique(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	other := client.Create(factories.User)

	client.ActingAs(&user).Put("/administrator/profile", url.Values{"name": {user.Name}, "email": {other.Email}}).
		AssertInvalid("email")
	client.ActingAs(&user).From("/administrator/profile").Put("/administrator/profile", url.Values{"name": {user.Name}, "email": {user.Email}}).
		AssertRedirectBack()
}

func TestUsersCanChangeTheirPassword(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).From("/administrator/profile").Put("/administrator/profile/password", url.Values{
		"current_password":      {"password"},
		"password":              {"new-secret-password"},
		"password_confirmation": {"new-secret-password"},
	}).AssertRedirectBack()

	fresh, err := model.Find[models.User](client.Context(), user.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !hash.Check("new-secret-password", fresh.Password) {
		t.Error("the password was not changed")
	}
	client.AssertDatabaseHas("audit_logs", db.Values{"event": "password-changed", "auditable_id": user.ID})
}

func TestChangingThePasswordRequiresTheCurrentOne(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Put("/administrator/profile/password", url.Values{
		"current_password":      {"wrong-password"},
		"password":              {"new-secret-password"},
		"password_confirmation": {"different"},
	}).AssertInvalidIn("updatePassword", "current_password", "password")
}

func TestUsersCanLogOutOtherDevices(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Post("/administrator/profile/other-sessions", url.Values{"_method": {"DELETE"}, "password": {"wrong"}}).
		AssertInvalidIn("logoutOtherDevices", "password")

	client.ActingAs(&user).From("/administrator/profile").Post("/administrator/profile/other-sessions", url.Values{"_method": {"DELETE"}, "password": {"password"}}).
		AssertRedirectBack().
		AssertAuthenticatedAs(&user)
	client.AssertDatabaseHas("audit_logs", db.Values{"event": "logout-other-devices", "auditable_id": user.ID})
}

func TestUsersCanDeleteTheirAccount(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Post("/administrator/profile", url.Values{"_method": {"DELETE"}, "password": {"wrong"}}).
		AssertInvalidIn("deleteAccount", "password")

	client.ActingAs(&user).Post("/administrator/profile", url.Values{"_method": {"DELETE"}, "password": {"password"}}).AssertRedirect("/administrator/login").
		AssertGuest()
	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "deleted_by": user.ID})
}

func TestTheLastSuperAdminCannotDeleteTheirAccount(t *testing.T) {
	client := tests.New(t)
	admin := superAdmin(t, client)

	client.ActingAs(&admin).Post("/administrator/profile", url.Values{"_method": {"DELETE"}, "password": {"password"}}).
		AssertInvalidIn("deleteAccount", "password")
	client.AssertDatabaseHas("users", db.Values{"id": admin.ID, "deleted_at": nil})
}
