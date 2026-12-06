package feature_test

import (
	"testing"

	"app/database/factories"
	"app/tests"
)

func TestGuestsCannotSeeTheDashboard(t *testing.T) {
	client := tests.New(t)

	client.GetJSON("/administrator/dashboard").AssertUnauthorized()
}

func TestSignedInUsersSeeTheDashboard(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Get("/administrator/dashboard").AssertOK().AssertInertia("Dashboard")
}
