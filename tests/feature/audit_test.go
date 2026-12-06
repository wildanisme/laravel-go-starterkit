package feature_test

import (
	"context"
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions"
	"app/audit"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func auditLogsFor(t *testing.T, client interface{ Context() context.Context }, auditableType string, id int64) []models.AuditLog {
	t.Helper()

	logs, err := model.Query[models.AuditLog]().
		WhereEq("auditable_type", auditableType).
		WhereEq("auditable_id", id).
		OrderBy("id").
		Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return logs
}

func TestCreatingAModelIsAudited(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User)
	ctx := auth.WithUser(client.Context(), &admin)

	role := models.Role{Name: "editor", Label: "Editor"}
	if err := model.Create(ctx, &role); err != nil {
		t.Fatal(err)
	}

	logs := auditLogsFor(t, client, "roles", role.ID)
	if len(logs) != 1 {
		t.Fatalf("expected one audit log, got %d", len(logs))
	}
	log := logs[0]
	if log.Event != "created" || log.UserID == nil || *log.UserID != admin.ID {
		t.Errorf("unexpected audit log: %+v", log)
	}
	if log.NewValues == nil || log.NewValues.V["name"] != "editor" {
		t.Errorf("expected the new values to hold the role, got %+v", log.NewValues)
	}
}

func TestUpdatingAModelAuditsOnlyTheChanges(t *testing.T) {
	client := tests.New(t)
	role := client.Create(factories.Role)

	if err := model.Update(client.Context(), &role, db.Values{"label": "Renamed"}); err != nil {
		t.Fatal(err)
	}

	logs := auditLogsFor(t, client, "roles", role.ID)
	log := logs[len(logs)-1]
	if log.Event != "updated" || log.UserID != nil {
		t.Fatalf("unexpected audit log: %+v", log)
	}
	if log.NewValues.V["label"] != "Renamed" || log.OldValues.V["label"] == "Renamed" {
		t.Errorf("expected the label change, got old=%v new=%v", log.OldValues.V, log.NewValues.V)
	}
	if _, ok := log.NewValues.V["name"]; ok {
		t.Error("expected unchanged columns to be left out")
	}
}

func TestPasswordsAreNeverAudited(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	if err := model.Update(client.Context(), &user, db.Values{"password": "new-hash"}); err != nil {
		t.Fatal(err)
	}

	for _, log := range auditLogsFor(t, client, "users", user.ID) {
		if log.NewValues != nil {
			if _, ok := log.NewValues.V["password"]; ok {
				t.Fatalf("expected the password to stay out of the audit log, got %+v", log.NewValues.V)
			}
		}
		if log.Event == "updated" {
			t.Errorf("expected a password-only change to leave no update entry, got %+v", log)
		}
	}
}

func TestSoftDeletesAreAuditedAsTrashedAndRestored(t *testing.T) {
	client := tests.New(t)
	menu := client.Create(factories.Menu)

	if err := actions.SoftDelete(client.Context(), &menu); err != nil {
		t.Fatal(err)
	}
	if err := actions.Restore(client.Context(), &menu); err != nil {
		t.Fatal(err)
	}

	logs := auditLogsFor(t, client, "menus", menu.ID)
	var events []string
	for _, log := range logs {
		events = append(events, log.Event)
	}
	if len(events) != 3 || events[1] != "trashed" || events[2] != "restored" {
		t.Errorf("expected created, trashed, restored, got %v", events)
	}
}

func TestDeletingAModelAuditsItsLastValues(t *testing.T) {
	client := tests.New(t)
	role := client.Create(factories.Role)

	if err := model.Delete(client.Context(), &role); err != nil {
		t.Fatal(err)
	}

	logs := auditLogsFor(t, client, "roles", role.ID)
	log := logs[len(logs)-1]
	if log.Event != "deleted" || log.OldValues == nil || log.OldValues.V["name"] != role.Name {
		t.Errorf("unexpected audit log: %+v", log)
	}
}

func TestEventsWithoutAModelCanBeAudited(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	err := audit.Record(client.Context(), audit.Entry{
		Event:  "login",
		Type:   "users",
		ID:     &user.ID,
		UserID: &user.ID,
		New:    map[string]any{"remember": true},
	})
	if err != nil {
		t.Fatal(err)
	}

	logs := auditLogsFor(t, client, "users", user.ID)
	log := logs[len(logs)-1]
	if log.Event != "login" || *log.UserID != user.ID || log.NewValues.V["remember"] != true {
		t.Errorf("unexpected audit log: %+v", log)
	}
	if log.IPAddress != nil {
		t.Error("expected no IP address outside a request")
	}
}
