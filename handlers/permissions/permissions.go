package permissions

import (
	"go.laravel.com/db"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/i18n"
	"app/models"
)

type Filters struct {
	Search string `json:"search"`
	Menu   int64  `json:"menu"`
}

func (f *Filters) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Search, rule.Max(100)))
}

type StorePermission struct {
	MenuID int64  `json:"menu_id"`
	Action string `json:"action"`
	Label  string `json:"label"`
}

func (f *StorePermission) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.MenuID, rule.Required, model.Exists[models.Menu]().
			WhereGroup(func(q *model.Builder[models.Menu]) *model.Builder[models.Menu] {
				return q.WhereNotNull("path").WhereNull("deleted_at")
			}).
			Message("Pick a page menu. Groups don't have permissions.")),
		rule.Field(&f.Action, rule.Required, rule.Max(30),
			rule.Regex(`^[a-z0-9]+(-[a-z0-9]+)*$`).Message("Use lowercase letters, numbers, and dashes only.")),
		rule.Field(&f.Label, rule.Required, rule.Max(100)),
	)
}

type UpdatePermission struct {
	Label string `json:"label"`
}

func (f *UpdatePermission) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Label, rule.Required, rule.Max(100)))
}

func Index(r *web.Request) *web.Response {
	filters, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}

	permissions, err := model.Query[models.Permission]().
		With("menu.parent").
		WithCount("roles").
		When(filters.Menu != 0, func(q *model.Builder[models.Permission]) *model.Builder[models.Permission] {
			return q.WhereEq("menu_id", filters.Menu)
		}).
		When(filters.Search != "", func(q *model.Builder[models.Permission]) *model.Builder[models.Permission] {
			return q.WhereGroup(func(q *model.Builder[models.Permission]) *model.Builder[models.Permission] {
				return q.WhereLike("name", "%"+filters.Search+"%", false).
					OrWhereLike("label", "%"+filters.Search+"%", false)
			})
		}).
		OrderBy("name").
		Paginate(r, r.Page(25))
	if err != nil {
		return web.Fail(err)
	}
	for i := range permissions.Items() {
		permissions.Items()[i].Localize(r)
	}

	menus, err := pageMenus(r)
	if err != nil {
		return web.Fail(err)
	}

	head.Merge(r, head.Head{Title: i18n.T(r, "Permissions")})

	return inertia.Render("permissions/Index", inertia.Props{
		"permissions": permissions.WithQueryString().OnEachSide(1),
		"menus":       menus,
		"filters":     filters,
	})
}

func Create(r *web.Request) *web.Response {
	filters, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}
	menus, err := pageMenus(r)
	if err != nil {
		return web.Fail(err)
	}

	head.Merge(r, head.Head{Title: i18n.T(r, "New permission")})

	return inertia.Render("permissions/Create", inertia.Props{"menus": menus, "menuId": filters.Menu})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StorePermission]()
	if err != nil {
		return web.Fail(err)
	}

	menu, err := model.Find[models.Menu](r, form.MenuID)
	if err != nil {
		return web.Fail(err)
	}
	taken, err := model.Query[models.Permission]().WhereEq("name", menu.Key+"."+form.Action).Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if taken {
		return web.Invalid("action", i18n.T(r, "The :menu menu already has this permission.", i18n.Args{"menu": menu.TitleTranslations.V.In(r, menu.Title)}))
	}

	if _, err := actions.CreatePermission(r, &menu, form.Action, form.Label); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", i18n.T(r, "Permission created."))

	return web.RedirectRoute("permissions.index")
}

func Edit(r *web.Request) *web.Response {
	permission, err := model.Query[models.Permission]().With("menu.parent").WithCount("roles").FromRoute(r, "permission")
	if err != nil {
		return web.Fail(err)
	}
	permission.Localize(r)

	head.Merge(r, head.Head{Title: i18n.T(r, "Edit :name", i18n.Args{"name": permission.Name})})

	return inertia.Render("permissions/Edit", inertia.Props{"permission": permission})
}

func Update(r *web.Request) *web.Response {
	permission, err := model.FromRoute[models.Permission](r, "permission")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[UpdatePermission]()
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Update(r, &permission, db.Values{"label": form.Label}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", i18n.T(r, "Permission updated."))

	return web.RedirectRoute("permissions.index")
}

func Destroy(r *web.Request) *web.Response {
	permission, err := model.FromRoute[models.Permission](r, "permission")
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &permission); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", i18n.T(r, "Permission deleted and removed from every role."))

	return web.Back()
}

func pageMenus(r *web.Request) ([]models.Menu, error) {
	menus, err := model.Query[models.Menu]().
		Scope(models.WithoutTrashed).
		WhereNotNull("path").
		With("parent").
		OrderBy("sort_order").
		OrderBy("id").
		Get(r)
	if menus == nil {
		menus = []models.Menu{}
	}
	models.LocalizeMenus(r, menus)

	return menus, err
}
