package feature_test

import (
	"testing"

	"go.laravel.com/auth"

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
