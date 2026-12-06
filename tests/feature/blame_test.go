package feature_test

import (
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestActorIsNilWithoutASignedInUser(t *testing.T) {
	client := tests.New(t)

	if id := models.ActorID(client.Context()); id != nil {
		t.Errorf("expected no actor, got %d", *id)
	}
}

func TestActorIsTheSignedInUser(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User)

	id := models.ActorID(auth.WithUser(client.Context(), &admin))
	if id == nil || *id != admin.ID {
		t.Errorf("expected actor %d, got %v", admin.ID, id)
	}
}

func TestWritesRecordWhoMadeThem(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User)
	ctx := auth.WithUser(client.Context(), &admin)

	role := models.Role{Name: "editor", Label: "Editor"}
	if err := model.Create(ctx, &role); err != nil {
		t.Fatal(err)
	}
	if role.CreatedBy == nil || *role.CreatedBy != admin.ID || role.UpdatedBy == nil || *role.UpdatedBy != admin.ID {
		t.Fatalf("expected the role to be blamed on the admin, got %+v", role)
	}

	editor := client.Create(factories.User)
	if err := model.Update(auth.WithUser(client.Context(), &editor), &role, db.Values{"label": "Editors"}); err != nil {
		t.Fatal(err)
	}
	if *role.CreatedBy != admin.ID || role.UpdatedBy == nil || *role.UpdatedBy != editor.ID {
		t.Errorf("expected only updated_by to change, got %+v", role)
	}
}

func TestSoftDeletesRecordWhoDeletedAndRestoreClearsIt(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User)
	ctx := auth.WithUser(client.Context(), &admin)
	menu := client.Create(factories.Menu)

	if err := actions.SoftDelete(ctx, &menu); err != nil {
		t.Fatal(err)
	}
	if menu.DeletedBy == nil || *menu.DeletedBy != admin.ID {
		t.Fatalf("expected deleted_by to be the admin, got %+v", menu.DeletedBy)
	}

	if err := actions.Restore(ctx, &menu); err != nil {
		t.Fatal(err)
	}
	if menu.DeletedBy != nil || menu.DeletedAt != nil {
		t.Errorf("expected restore to clear the deletion, got %+v", menu)
	}
}

func TestSystemWritesLeaveBlameEmpty(t *testing.T) {
	client := tests.New(t)
	role := models.Role{Name: "system", Label: "System"}

	if err := model.Create(client.Context(), &role); err != nil {
		t.Fatal(err)
	}

	if role.CreatedBy != nil || role.UpdatedBy != nil {
		t.Errorf("expected no blame for a system write, got %+v", role)
	}
}
