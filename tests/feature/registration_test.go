package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func signUp(email string) url.Values {
	return url.Values{
		"name":                  {"Taylor Otwell"},
		"email":                 {email},
		"password":              {"secret-password"},
		"password_confirmation": {"secret-password"},
	}
}

func TestTheRegistrationPageRenders(t *testing.T) {
	client := tests.New(t)

	client.Get("/administrator/register").AssertOK().AssertInertia("auth/Register")
}

func TestNewUsersCanRegisterAndGetTheDefaultRole(t *testing.T) {
	client := tests.New(t)
	role := client.Create(factories.Role, func(role *models.Role) { role.Name = models.DefaultRole })

	client.Post("/administrator/register", signUp("Taylor@Example.com")).
		AssertRedirect("/administrator/dashboard").
		AssertAuthenticated()

	user, err := model.Query[models.User]().With("roles").WhereEq("email", "taylor@example.com").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(user.Roles) != 1 || user.Roles[0].ID != role.ID {
		t.Errorf("expected the user to get the default role, got %+v", user.Roles)
	}
}

func TestRegistrationRequiresAUniqueEmail(t *testing.T) {
	client := tests.New(t)
	existing := client.Create(factories.User)

	client.Post("/administrator/register", signUp(existing.Email)).AssertInvalid("email").AssertGuest()
}

func TestRegistrationRequiresAConfirmedPassword(t *testing.T) {
	client := tests.New(t)
	form := signUp("new@example.com")
	form.Set("password_confirmation", "something-else")

	client.Post("/administrator/register", form).AssertInvalid("password").AssertGuest()
}

func TestRegistrationIsThrottled(t *testing.T) {
	client := tests.New(t)

	for range 5 {
		client.Post("/administrator/register", url.Values{})
	}

	client.Post("/administrator/register", signUp("late@example.com")).AssertTooManyRequests()
}
