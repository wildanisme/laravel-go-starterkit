package feature_test

import (
	"fmt"
	"testing"

	"go.laravel.com/model"

	"app/audit"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestUsersWithoutPermissionCannotReadAuditLogs(t *testing.T) {
	client := tests.New(t)
	user := userWithPermissions(t, client, "users.view")

	client.ActingAs(&user).Get("/administrator/audit-logs").AssertForbidden()
}

func TestAuditLogsAreListedNewestFirstAndFiltered(t *testing.T) {
	client := tests.New(t)
	viewer := userWithPermissions(t, client, "audit-logs.view")
	ctx := client.Context()
	subject := client.Create(factories.User)
	if err := audit.Record(ctx, audit.Entry{Event: "login", UserID: &subject.ID}); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&viewer).Get("/administrator/audit-logs").
		AssertOK().
		AssertInertia("audit-logs/Index").
		AssertProp("logs.data.0.event", "login").
		AssertProp("logs.data.0.user.id", subject.ID).
		AssertPropMissing("logs.data.0.user.password")

	client.ActingAs(&viewer).Get("/administrator/audit-logs?event=login").AssertOK().AssertProp("logs.total", 1)
	client.ActingAs(&viewer).Get(fmt.Sprintf("/administrator/audit-logs?user=%d", subject.ID)).AssertOK().AssertProp("logs.total", 1)
	client.ActingAs(&viewer).Get("/administrator/audit-logs?type=users&event=created").AssertOK().AssertProp("logs.data.0.auditable_type", "users")
	client.ActingAs(&viewer).Get("/administrator/audit-logs?from=2000-01-01&to=2000-01-31").AssertOK().AssertProp("logs.total", 0)
}

func TestInvalidAuditLogDateFiltersAreIgnored(t *testing.T) {
	client := tests.New(t)
	viewer := userWithPermissions(t, client, "audit-logs.view")

	client.ActingAs(&viewer).Get("/administrator/audit-logs?from=2026-02-01&to=2026-01-01").AssertOK().
		AssertProp("filters.from", "2026-02-01").
		AssertProp("filters.to", "")
	client.ActingAs(&viewer).Get("/administrator/audit-logs?from=yesterday").AssertOK().AssertProp("filters.from", "")
}

func TestAnAuditLogShowsItsChanges(t *testing.T) {
	client := tests.New(t)
	viewer := userWithPermissions(t, client, "audit-logs.view")
	ctx := client.Context()
	role := client.Create(factories.Role)
	original := role.Label
	if err := model.Update(ctx, &role, map[string]any{"label": "Changed"}); err != nil {
		t.Fatal(err)
	}

	log, err := model.Query[models.AuditLog]().
		WhereEq("auditable_type", "roles").
		WhereEq("auditable_id", role.ID).
		WhereEq("event", "updated").
		First(ctx)
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&viewer).Get(fmt.Sprintf("/administrator/audit-logs/%d", log.ID)).
		AssertOK().
		AssertInertia("audit-logs/Show").
		AssertProp("log.new_values.label", "Changed").
		AssertProp("log.old_values.label", original)
}
