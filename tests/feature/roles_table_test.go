package feature_test

import (
	"testing"

	"go.laravel.com/model"

	"app/models"
	"app/tests"
)

func TestRolesAreStored(t *testing.T) {
	client := tests.New(t)
	role := models.Role{Name: "editor", Label: "Editor"}

	if err := model.Create(client.Context(), &role); err != nil {
		t.Fatal(err)
	}

	found, err := model.Find[models.Role](client.Context(), role.ID)
	if err != nil {
		t.Fatal(err)
	}

	if found.Name != "editor" || found.Label != "Editor" {
		t.Errorf("unexpected role: %+v", found)
	}
}

func TestRoleNamesAreUnique(t *testing.T) {
	client := tests.New(t)

	if err := model.Create(client.Context(), &models.Role{Name: "editor", Label: "Editor"}); err != nil {
		t.Fatal(err)
	}

	if err := model.Create(client.Context(), &models.Role{Name: "editor", Label: "Another"}); err == nil {
		t.Error("expected a duplicate role name to be rejected")
	}
}
