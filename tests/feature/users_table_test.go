package feature_test

import (
	"testing"

	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestNewUsersAreActiveByDefault(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	found, err := model.Find[models.User](client.Context(), user.ID)
	if err != nil {
		t.Fatal(err)
	}

	if !found.Active() {
		t.Error("expected a new user to be active")
	}
	if found.DeletedAt != nil || found.CreatedBy != nil || found.UpdatedBy != nil || found.DeletedBy != nil {
		t.Error("expected soft delete and blame columns to start empty")
	}
}

func TestUsersCanBeCreatedInactive(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User, func(user *models.User) {
		user.IsActive = new(false)
	})

	found, err := model.Find[models.User](client.Context(), user.ID)
	if err != nil {
		t.Fatal(err)
	}

	if found.Active() {
		t.Error("expected the user to be stored as inactive")
	}
}

func TestBlameColumnsReferenceUsers(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User)
	user := client.Create(factories.User, func(user *models.User) {
		user.CreatedBy = &admin.ID
		user.UpdatedBy = &admin.ID
	})

	if err := model.Delete(client.Context(), &admin); err != nil {
		t.Fatal(err)
	}

	found, err := model.Find[models.User](client.Context(), user.ID)
	if err != nil {
		t.Fatal(err)
	}

	if found.CreatedBy != nil || found.UpdatedBy != nil {
		t.Error("expected blame columns to be cleared when the referenced user is deleted")
	}
}
