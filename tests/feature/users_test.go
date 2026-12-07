package feature_test

import (
	"fmt"
	"net/url"
	"strconv"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func userForm(name, email string, roleIDs ...int64) url.Values {
	form := url.Values{
		"name":                  {name},
		"email":                 {email},
		"password":              {"secret-password"},
		"password_confirmation": {"secret-password"},
		"is_active":             {"true"},
	}
	for _, id := range roleIDs {
		form.Add("role_ids[]", strconv.FormatInt(id, 10))
	}

	return form
}

func TestGuestsAreSentToLoginFromUsers(t *testing.T) {
	client := tests.New(t)

	client.Get("/administrator/users").AssertRedirect("/administrator/login")
}

func TestUsersWithoutPermissionCannotListUsers(t *testing.T) {
	client := tests.New(t)
	user := userWithPermissions(t, client, "dashboard.view")

	client.ActingAs(&user).Get("/administrator/users").AssertForbidden()
}

func TestUsersWithPermissionCanListUsers(t *testing.T) {
	client := tests.New(t)
	viewer := userWithPermissions(t, client, "users.view")

	client.ActingAs(&viewer).Get("/administrator/users").
		AssertOK().
		AssertInertia("users/Index").
		AssertProp("users.total", 1).
		AssertPropMissing("users.data.0.password")
}

func TestAnInactiveMenuRevokesAccessToItsPages(t *testing.T) {
	client := tests.New(t)
	viewer := userWithPermissions(t, client, "users.view")
	menu := menuKeyed(t, client.Context(), client, "users")

	if err := model.Update(client.Context(), &menu, db.Values{"is_active": false}); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&viewer).Get("/administrator/users").AssertForbidden()
}

func TestSuperAdminsReachEveryPage(t *testing.T) {
	client := tests.New(t)
	admin := superAdmin(t, client)

	client.ActingAs(&admin).Get("/administrator/users").AssertOK()
	client.ActingAs(&admin).Get("/administrator/users/create").AssertOK().AssertInertia("users/Create")
}

func TestUsersCanBeSearchedAndFiltered(t *testing.T) {
	client := tests.New(t)
	viewer := userWithPermissions(t, client, "users.view")
	client.Create(factories.User, func(u *models.User) { u.Name = "Zelda Search" })
	client.Create(factories.User.State(factories.Inactive), func(u *models.User) { u.Name = "Inactive Person" })

	client.ActingAs(&viewer).Get("/administrator/users?search=zelda").AssertOK().
		AssertProp("users.total", 1).
		AssertProp("users.data.0.name", "Zelda Search")

	client.ActingAs(&viewer).Get("/administrator/users?status=inactive").AssertOK().
		AssertProp("users.total", 1).
		AssertProp("users.data.0.name", "Inactive Person")
}

func TestUsersCanBeCreatedWithRoles(t *testing.T) {
	client := tests.New(t)
	creator := userWithPermissions(t, client, "users.view", "users.create")
	role := client.Create(factories.Role)

	client.ActingAs(&creator).Post("/administrator/users", userForm("New Person", "New@Example.com", role.ID)).
		AssertRedirect("/administrator/users")

	user, err := model.Query[models.User]().With("roles").WhereEq("email", "new@example.com").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if !user.Active() || len(user.Roles) != 1 || user.Roles[0].ID != role.ID {
		t.Errorf("unexpected user: %+v", user)
	}
	if user.CreatedBy == nil || *user.CreatedBy != creator.ID {
		t.Errorf("expected the creator to be blamed, got %v", user.CreatedBy)
	}
}

func TestCreatingAUserValidatesInput(t *testing.T) {
	client := tests.New(t)
	creator := userWithPermissions(t, client, "users.create")

	client.ActingAs(&creator).Post("/administrator/users", url.Values{"email": {"not-an-email"}}).
		AssertInvalid("name", "email", "password")
}

func TestOnlySuperAdminsCanGrantTheSuperAdminRole(t *testing.T) {
	client := tests.New(t)
	creator := userWithPermissions(t, client, "users.create")
	role := roleNamed(t, client, models.SuperAdminRole)

	client.ActingAs(&creator).Post("/administrator/users", userForm("Sneaky", "sneaky@example.com", role.ID)).
		AssertInvalid("role_ids")
	client.AssertDatabaseMissing("users", db.Values{"email": "sneaky@example.com"})
}

func TestUsersCanBeUpdatedAndRoleChangesAreAudited(t *testing.T) {
	client := tests.New(t)
	editor := userWithPermissions(t, client, "users.update")
	user := client.Create(factories.User)
	role := client.Create(factories.Role)

	form := userForm("Renamed", user.Email, role.ID)
	form.Del("password")
	form.Del("password_confirmation")
	client.ActingAs(&editor).Put(fmt.Sprintf("/administrator/users/%d", user.ID), form).AssertRedirect("/administrator/users")

	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "name": "Renamed", "updated_by": editor.ID})
	client.AssertDatabaseHas("role_user", db.Values{"user_id": user.ID, "role_id": role.ID})
	client.AssertDatabaseHas("audit_logs", db.Values{"event": "roles-synced", "auditable_id": user.ID, "user_id": editor.ID})
}

func TestAdminsCannotEditSuperAdmins(t *testing.T) {
	client := tests.New(t)
	editor := userWithPermissions(t, client, "users.update")
	target := superAdmin(t, client)

	client.ActingAs(&editor).Get(fmt.Sprintf("/administrator/users/%d/edit", target.ID)).AssertForbidden()
}

func TestUsersCannotEditThemselvesFromTheUsersPage(t *testing.T) {
	client := tests.New(t)
	editor := userWithPermissions(t, client, "users.update")

	form := userForm(editor.Name, editor.Email)
	form.Set("is_active", "false")
	form.Del("password")
	client.ActingAs(&editor).Put(fmt.Sprintf("/administrator/users/%d", editor.ID), form).AssertForbidden()
}

func TestSuperAdminsChangeTheirOwnAccountFromTheProfile(t *testing.T) {
	client := tests.New(t)
	admin := superAdmin(t, client)
	form := userForm(admin.Name, admin.Email)
	form.Del("password")
	client.ActingAs(&admin).Put(fmt.Sprintf("/administrator/users/%d", admin.ID), form).AssertForbidden()
}

func TestUsersCanBeTrashedRestoredAndDeleted(t *testing.T) {
	client := tests.New(t)
	manager := userWithPermissions(t, client, "users.view", "users.soft-delete", "users.restore", "users.delete")
	user := client.Create(factories.User)
	path := fmt.Sprintf("/administrator/users/%d", user.ID)
	trashPath := fmt.Sprintf("/administrator/trashed-users/%d", user.ID)

	client.ActingAs(&manager).From("/administrator/users").Delete(path).AssertRedirectBack()
	client.ActingAs(&manager).Get("/administrator/users?trashed=1").AssertOK().AssertProp("users.data.0.id", user.ID)
	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "deleted_by": manager.ID})

	client.ActingAs(&manager).From("/administrator/users?trashed=1").Put(trashPath, nil).AssertRedirectBack()
	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "deleted_at": nil})

	client.ActingAs(&manager).From("/administrator/users").Delete(path).AssertRedirectBack()
	client.ActingAs(&manager).From("/administrator/users?trashed=1").Delete(trashPath).AssertRedirectBack()
	client.AssertDatabaseMissing("users", db.Values{"id": user.ID})
}

func TestUsersCannotTrashThemselves(t *testing.T) {
	client := tests.New(t)
	manager := userWithPermissions(t, client, "users.soft-delete")

	client.ActingAs(&manager).Delete(fmt.Sprintf("/administrator/users/%d", manager.ID)).AssertForbidden()
}

func TestTrashedUsersCannotBeEdited(t *testing.T) {
	client := tests.New(t)
	editor := userWithPermissions(t, client, "users.update")
	user := client.Create(factories.User)
	if err := actions.SoftDelete(client.Context(), &user); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&editor).Get(fmt.Sprintf("/administrator/users/%d/edit", user.ID)).AssertNotFound()
}
