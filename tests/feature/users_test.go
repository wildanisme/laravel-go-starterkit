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

	client.Get("/users").AssertRedirect("/login")
}

func TestUsersWithoutPermissionCannotListUsers(t *testing.T) {
	client := tests.New(t)
	user := userWithPermissions(t, client, "dashboard.view")

	client.ActingAs(&user).Get("/users").AssertForbidden()
}

func TestUsersWithPermissionCanListUsers(t *testing.T) {
	client := tests.New(t)
	viewer := userWithPermissions(t, client, "users.view")

	client.ActingAs(&viewer).Get("/users").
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

	client.ActingAs(&viewer).Get("/users").AssertForbidden()
}

func TestSuperAdminsReachEveryPage(t *testing.T) {
	client := tests.New(t)
	admin := superAdmin(t, client)

	client.ActingAs(&admin).Get("/users").AssertOK()
	client.ActingAs(&admin).Get("/users/create").AssertOK().AssertInertia("users/Create")
}

func TestUsersCanBeSearchedAndFiltered(t *testing.T) {
	client := tests.New(t)
	viewer := userWithPermissions(t, client, "users.view")
	client.Create(factories.User, func(u *models.User) { u.Name = "Zelda Search" })
	client.Create(factories.User.State(factories.Inactive), func(u *models.User) { u.Name = "Inactive Person" })

	client.ActingAs(&viewer).Get("/users?search=zelda").AssertOK().
		AssertProp("users.total", 1).
		AssertProp("users.data.0.name", "Zelda Search")

	client.ActingAs(&viewer).Get("/users?status=inactive").AssertOK().
		AssertProp("users.total", 1).
		AssertProp("users.data.0.name", "Inactive Person")
}

func TestUsersCanBeCreatedWithRoles(t *testing.T) {
	client := tests.New(t)
	creator := userWithPermissions(t, client, "users.view", "users.create")
	role := client.Create(factories.Role)

	client.ActingAs(&creator).Post("/users", userForm("New Person", "New@Example.com", role.ID)).
		AssertRedirect("/users")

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

	client.ActingAs(&creator).Post("/users", url.Values{"email": {"not-an-email"}}).
		AssertInvalid("name", "email", "password")
}

func TestOnlySuperAdminsCanGrantTheSuperAdminRole(t *testing.T) {
	client := tests.New(t)
	creator := userWithPermissions(t, client, "users.create")
	role := roleNamed(t, client, models.SuperAdminRole)

	client.ActingAs(&creator).Post("/users", userForm("Sneaky", "sneaky@example.com", role.ID)).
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
	client.ActingAs(&editor).Put(fmt.Sprintf("/users/%d", user.ID), form).AssertRedirect("/users")

	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "name": "Renamed", "updated_by": editor.ID})
	client.AssertDatabaseHas("role_user", db.Values{"user_id": user.ID, "role_id": role.ID})
	client.AssertDatabaseHas("audit_logs", db.Values{"event": "roles-synced", "auditable_id": user.ID, "user_id": editor.ID})
}

func TestAdminsCannotEditSuperAdmins(t *testing.T) {
	client := tests.New(t)
	editor := userWithPermissions(t, client, "users.update")
	target := superAdmin(t, client)

	client.ActingAs(&editor).Get(fmt.Sprintf("/users/%d/edit", target.ID)).AssertForbidden()
}

func TestUsersCannotDeactivateThemselves(t *testing.T) {
	client := tests.New(t)
	editor := userWithPermissions(t, client, "users.update")

	form := userForm(editor.Name, editor.Email)
	form.Set("is_active", "false")
	form.Del("password")
	client.ActingAs(&editor).Put(fmt.Sprintf("/users/%d", editor.ID), form).AssertInvalid("is_active")
}

func TestTheLastSuperAdminKeepsTheRole(t *testing.T) {
	client := tests.New(t)
	admin := superAdmin(t, client)
	form := userForm(admin.Name, admin.Email)
	form.Del("password")
	client.ActingAs(&admin).Put(fmt.Sprintf("/users/%d", admin.ID), form).AssertInvalid("role_ids")
}

func TestUsersCanBeTrashedRestoredAndDeleted(t *testing.T) {
	client := tests.New(t)
	manager := userWithPermissions(t, client, "users.view", "users.soft-delete", "users.restore", "users.delete")
	user := client.Create(factories.User)
	path := fmt.Sprintf("/users/%d", user.ID)
	trashPath := fmt.Sprintf("/trashed-users/%d", user.ID)

	client.ActingAs(&manager).From("/users").Delete(path).AssertRedirectBack()
	client.ActingAs(&manager).Get("/users?trashed=1").AssertOK().AssertProp("users.data.0.id", user.ID)
	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "deleted_by": manager.ID})

	client.ActingAs(&manager).From("/users?trashed=1").Put(trashPath, nil).AssertRedirectBack()
	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "deleted_at": nil})

	client.ActingAs(&manager).From("/users").Delete(path).AssertRedirectBack()
	client.ActingAs(&manager).From("/users?trashed=1").Delete(trashPath).AssertRedirectBack()
	client.AssertDatabaseMissing("users", db.Values{"id": user.ID})
}

func TestUsersCannotTrashThemselves(t *testing.T) {
	client := tests.New(t)
	manager := userWithPermissions(t, client, "users.soft-delete")

	client.ActingAs(&manager).Delete(fmt.Sprintf("/users/%d", manager.ID)).AssertInvalid("user")
}

func TestTrashedUsersCannotBeEdited(t *testing.T) {
	client := tests.New(t)
	editor := userWithPermissions(t, client, "users.update")
	user := client.Create(factories.User)
	if err := actions.SoftDelete(client.Context(), &user); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&editor).Get(fmt.Sprintf("/users/%d/edit", user.ID)).AssertNotFound()
}
