package feature_test

import (
	"testing"

	"app/database/factories"
	"app/tests"
)

func TestGuestsShareNoUser(t *testing.T) {
	client := tests.New(t)

	client.Get("/").AssertOK().AssertProp("auth.user", nil)
}

func TestSignedInUsersAreSharedWithoutSecrets(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Get("/").
		AssertOK().
		AssertProp("auth.user.email", user.Email).
		AssertPropMissing("auth.user.password").
		AssertPropMissing("auth.user.remember_token")
}
