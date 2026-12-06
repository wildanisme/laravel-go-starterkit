package feature_test

import (
	"testing"

	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestSoftDeletedUsersAreHiddenUntilRestored(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	user := client.Create(factories.User)

	if err := actions.SoftDelete(ctx, &user); err != nil {
		t.Fatal(err)
	}

	visible, err := model.Query[models.User]().Scope(models.WithoutTrashed).WhereEq("id", user.ID).Exists(ctx)
	if err != nil {
		t.Fatal(err)
	}
	trashed, err := model.Query[models.User]().Scope(models.OnlyTrashed).WhereEq("id", user.ID).Exists(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if visible || !trashed {
		t.Fatalf("expected the user to be trashed, visible=%v trashed=%v", visible, trashed)
	}

	if err := actions.Restore(ctx, &user); err != nil {
		t.Fatal(err)
	}

	visible, err = model.Query[models.User]().Scope(models.WithoutTrashed).WhereEq("id", user.ID).Exists(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if !visible || user.DeletedAt != nil {
		t.Error("expected the restored user to be visible again")
	}
}
