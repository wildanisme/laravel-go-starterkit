package feature_test

import (
	"net/url"
	"testing"

	"app/database/factories"
	"app/tests"
)

func TestValidationErrorsComeBackInTheRequestsLanguage(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).WithHeader("Accept-Language", "id-ID,id;q=0.9").
		Put("/administrator/profile", url.Values{"name": {""}, "email": {"not-an-email"}}).
		AssertInvalidMessage("name", "Kolom nama wajib diisi.").
		AssertInvalidMessage("email", "Kolom email harus berupa alamat email yang valid.")

	client.ActingAs(&user).
		Put("/administrator/profile", url.Values{"name": {""}, "email": {user.Email}}).
		AssertInvalidMessage("name", "The name field is required.")
}
