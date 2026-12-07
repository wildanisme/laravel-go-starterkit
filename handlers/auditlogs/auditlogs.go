package auditlogs

import (
	"time"

	"go.laravel.com/db"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/i18n"
	"app/models"
)

const day = "2006-01-02"

type Filters struct {
	User  int64  `json:"user"`
	Type  string `json:"type"`
	Event string `json:"event"`
	From  string `json:"from"`
	To    string `json:"to"`
}

func (f *Filters) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Type, rule.Max(50)),
		rule.Field(&f.Event, rule.Max(50)),
		rule.Field(&f.From, rule.Date),
		rule.Field(&f.To, rule.Date, rule.When(f.From != "", rule.AfterOrEqual(&f.From))),
	)
}

func Index(r *web.Request) *web.Response {
	filters, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}

	query := model.Query[models.AuditLog]().With("user", "impersonator").
		When(filters.User != 0, func(q *model.Builder[models.AuditLog]) *model.Builder[models.AuditLog] {
			return q.WhereEq("user_id", filters.User)
		}).
		When(filters.Type != "", func(q *model.Builder[models.AuditLog]) *model.Builder[models.AuditLog] {
			return q.WhereEq("auditable_type", filters.Type)
		}).
		When(filters.Event != "", func(q *model.Builder[models.AuditLog]) *model.Builder[models.AuditLog] {
			return q.WhereEq("event", filters.Event)
		})
	if from, err := time.Parse(day, filters.From); err == nil {
		query = query.WhereGe("created_at", from)
	}
	if to, err := time.Parse(day, filters.To); err == nil {
		query = query.WhereLt("created_at", to.AddDate(0, 0, 1))
	}

	logs, err := query.Latest("created_at").Latest("id").Paginate(r, r.Page(25))
	if err != nil {
		return web.Fail(err)
	}

	options, err := filterOptions(r)
	if err != nil {
		return web.Fail(err)
	}

	head.Merge(r, head.Head{Title: i18n.T(r, "Audit logs")})

	return inertia.Render("audit-logs/Index", inertia.Props{
		"logs":    logs.WithQueryString().OnEachSide(1),
		"filters": filters,
		"options": options,
	})
}

func Show(r *web.Request) *web.Response {
	log, err := model.Query[models.AuditLog]().With("user", "impersonator").FromRoute(r, "auditLog")
	if err != nil {
		return web.Fail(err)
	}

	head.Merge(r, head.Head{Title: i18n.T(r, "Audit log #:id", i18n.Args{"id": log.ID})})

	return inertia.Render("audit-logs/Show", inertia.Props{"log": log})
}

type option struct {
	Value any    `json:"value"`
	Label string `json:"label"`
}

func filterOptions(r *web.Request) (map[string][]option, error) {
	types, err := db.Table("audit_logs").Distinct().WhereNotNull("auditable_type").OrderBy("auditable_type").Pluck[string](r, "auditable_type")
	if err != nil {
		return nil, err
	}
	events, err := db.Table("audit_logs").Distinct().OrderBy("event").Pluck[string](r, "event")
	if err != nil {
		return nil, err
	}
	users, err := model.Query[models.User]().
		WhereIn("id", db.Table("audit_logs").Distinct().WhereNotNull("user_id").Select("user_id")).
		OrderBy("name").
		Get(r)
	if err != nil {
		return nil, err
	}

	options := map[string][]option{"types": {}, "events": {}, "users": {}}
	for _, value := range types {
		options["types"] = append(options["types"], option{value, value})
	}
	for _, value := range events {
		options["events"] = append(options["events"], option{value, value})
	}
	for _, user := range users {
		options["users"] = append(options["users"], option{user.ID, user.Name + " <" + user.Email + ">"})
	}

	return options, nil
}
